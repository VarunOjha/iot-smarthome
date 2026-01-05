use rand::Rng;
use std::time::{SystemTime, UNIX_EPOCH};

#[derive(Clone, Debug)]
pub enum Kind { Thermostat, Bulb, Plug, Fan }

#[derive(Clone, Debug)]
pub struct DeviceCfg { pub id: String, pub name: String, pub kind: Kind }

#[derive(Clone, Debug, Default)]
pub struct Cache {
    pub temperature: f64,
    pub heating: bool,
    pub color: String,
    pub brightness: i32,
    pub plug_on: bool,
    pub fan_speed: i32,
}

impl Cache {
    pub fn new(kind: &Kind) -> Self {
        let mut c = Cache::default();
        match kind {
            Kind::Thermostat => { c.temperature = 22.0; c.heating = false; }
            Kind::Bulb => { c.color = "white".into(); c.brightness = 50; }
            Kind::Plug => { c.plug_on = false; }
            Kind::Fan => { c.fan_speed = 0; }
        }
        c
    }

    pub fn tick(&mut self, kind: &Kind) {
        let mut rng = rand::thread_rng();
        match kind {
            Kind::Thermostat => {
                let drift: f64 = rng.gen_range(-0.05..0.05);
                self.temperature = (self.temperature + drift).clamp(16.0, 28.0);
            }
            Kind::Bulb => { /* no idle drift */ }
            Kind::Plug => { /* no idle drift */ }
            Kind::Fan => { /* no idle drift */ }
        }
    }

    pub fn now_ms() -> i64 {
        SystemTime::now().duration_since(UNIX_EPOCH).unwrap().as_millis() as i64
    }
}
