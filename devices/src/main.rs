use clap::Parser;
use tokio::{task, time::{sleep, Duration}};
use tokio_stream::wrappers::ReceiverStream;
use tracing::{info, warn};
use uuid::Uuid;

mod device;
use device::*;

pub mod iot { tonic::include_proto!("iot"); }
use iot::{device_sync_client::DeviceSyncClient, ClientMessage, DeviceIdentity, DeviceState, Heartbeat,
          ThermostatState, BulbState, PlugState, FanState};

#[derive(Parser, Debug)]
#[command(name="devices")] 
struct Args {
    /// How many times to replicate the full set {thermostat,bulb,plug,fan}
    #[arg(long, env = "REPLICAS", default_value_t = 1)]
    replicas: usize,
    /// gRPC address (e.g. http://localhost:50051 or http://backend:50051)
    #[arg(long, env = "GRPC_ADDR", default_value = "http://localhost:50051")]
    grpc_addr: String,
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing_subscriber::fmt()
        .with_env_filter(std::env::var("RUST_LOG").unwrap_or_else(|_| "info".into()))
        .init();
    let args = Args::parse();

    // spawn a set of 4*replicas devices
    let mut handles = Vec::new();
    for i in 0..args.replicas {
        handles.push(spawn_device(args.grpc_addr.clone(), Kind::Thermostat, format!("Thermostat-{}", i)));
        handles.push(spawn_device(args.grpc_addr.clone(), Kind::Bulb,       format!("Bulb-{}", i)));
        handles.push(spawn_device(args.grpc_addr.clone(), Kind::Plug,       format!("Plug-{}", i)));
        handles.push(spawn_device(args.grpc_addr.clone(), Kind::Fan,        format!("Fan-{}", i)));
    }
    for h in handles { let _ = h.await; }
    Ok(())
}

fn spawn_device(grpc_addr: String, kind: Kind, name: String) -> task::JoinHandle<()> {
    task::spawn(async move {
        let id = Uuid::new_v4().to_string();
        let cfg = DeviceCfg { id: id.clone(), name: name.clone(), kind: kind.clone() };
        let mut cache = Cache::new(&kind);

        loop {
            match run_one(&grpc_addr, &cfg, &mut cache).await {
                Ok(_) => { warn!(device=%id, "stream ended, reconnecting in 2s"); sleep(Duration::from_secs(2)).await; }
                Err(e) => { warn!(device=%id, error=%e, "stream error, reconnecting in 2s"); sleep(Duration::from_secs(2)).await; }
            }
        }
    })
}

async fn run_one(grpc_addr: &str, cfg: &DeviceCfg, cache: &mut Cache) -> anyhow::Result<()> {
    let mut client = DeviceSyncClient::connect(grpc_addr.to_string()).await?;

    // Channel used to send ClientMessage into the stream
    let (tx, rx) = tokio::sync::mpsc::channel::<ClientMessage>(32);
    let outbound = ReceiverStream::new(rx);

    // Start bidi stream
    let mut inbound = client.sync(outbound).await?.into_inner();

    // Say hello first
    tx.send(ClientMessage { payload: Some(iot::client_message::Payload::Hello(DeviceIdentity{
        device_id: cfg.id.clone(),
        kind: kind_str(&cfg.kind).to_string(),
        name: cfg.name.clone(),
    }))}).await.ok();

    // Sender: periodic telemetry + heartbeat
    let id = cfg.id.clone();
    let kind = cfg.kind.clone();
    let mut tx_clone = tx.clone();
    let mut ticker = tokio::time::interval(Duration::from_millis(900));
    let mut hb = tokio::time::interval(Duration::from_secs(5));
    tokio::spawn(async move {
        loop {
            tokio::select! {
                _ = ticker.tick() => {
                    let mut c = cache_snapshot(&cache);
                    let ts = Cache::now_ms();
                    let st = make_state(&id, &kind, &mut c, ts);
                    if tx_clone.send(ClientMessage{ payload: Some(iot::client_message::Payload::Telemetry(st))}).await.is_err() { break; }
                }
                _ = hb.tick() => {
                    let _ = tx_clone.send(ClientMessage{ payload: Some(iot::client_message::Payload::Heartbeat(Heartbeat{ device_id: id.clone(), ts_unix_ms: Cache::now_ms() }))}).await;
                }
            }
        }
    });

    // Receiver: apply commands
    while let Some(msg) = inbound.message().await? {
        if let Some(iot::server_message::Payload::Command(cmd)) = msg.payload {
            apply_command(cache, &cfg.kind, &cmd);
            // Send ack back
            let _ = tx.send(ClientMessage{ payload: Some(iot::client_message::Payload::Ack(iot::Ack{ device_id: cfg.id.clone(), ref_: cmd.ref_.clone() }))}).await;
        }
    }
    Ok(())
}

fn kind_str(k: &Kind) -> &'static str { match k { Kind::Thermostat=>"thermostat", Kind::Bulb=>"bulb", Kind::Plug=>"plug", Kind::Fan=>"fan" } }

fn cache_snapshot(c:&Cache)->Cache{ Cache{ ..c.clone() } }

fn make_state(id:&str, kind:&Kind, cache:&mut Cache, ts:i64) -> DeviceState {
    cache.tick(kind);
    match kind {
        Kind::Thermostat => DeviceState{ device_id: id.into(), ts_unix_ms: ts, state: Some(iot::device_state::State::Thermostat(ThermostatState{ temperature: cache.temperature, heating: cache.heating })) },
        Kind::Bulb       => DeviceState{ device_id: id.into(), ts_unix_ms: ts, state: Some(iot::device_state::State::Bulb(BulbState{ color: cache.color.clone(), brightness: cache.brightness })) },
        Kind::Plug       => DeviceState{ device_id: id.into(), ts_unix_ms: ts, state: Some(iot::device_state::State::Plug(PlugState{ on: cache.plug_on })) },
        Kind::Fan        => DeviceState{ device_id: id.into(), ts_unix_ms: ts, state: Some(iot::device_state::State::Fan(FanState{ speed: cache.fan_speed })) },
    }
}

fn apply_command(cache:&mut Cache, kind:&Kind, cmd:&iot::Command){
    use iot::command::DesiredState::*;
    match (&kind, cmd.desired_state.as_ref()) {
        (Kind::Thermostat, Some(SetThermostat(s))) => { cache.temperature = s.temperature; cache.heating = s.heating; }
        (Kind::Bulb,       Some(SetBulb(s)))       => { cache.color = s.color.clone(); cache.brightness = s.brightness; }
        (Kind::Plug,       Some(SetPlug(s)))       => { cache.plug_on = s.on; }
        (Kind::Fan,        Some(SetFan(s)))        => { cache.fan_speed = s.speed; }
        _ => {}
    }
}
