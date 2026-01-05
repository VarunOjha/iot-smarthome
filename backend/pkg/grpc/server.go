package grpcserver

import (
	"encoding/json"
	"io"
	"log"
	"time"

	iotpb "github.com/example/iot-smart-home/backend/generated"
	"github.com/example/iot-smart-home/backend/pkg/hub"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeviceSyncServer struct {
	pool *pgxpool.Pool
	hub  *hub.Hub
	iotpb.UnimplementedDeviceSyncServer
}

func New(pool *pgxpool.Pool, h *hub.Hub) *DeviceSyncServer {
	return &DeviceSyncServer{pool: pool, hub: h}
}

func (s *DeviceSyncServer) Sync(stream iotpb.DeviceSync_SyncServer) error {
	ctx := stream.Context()
	var deviceID, kind, name string

	first, err := stream.Recv()
	if err != nil {
		return err
	}
	if hello := first.GetHello(); hello != nil {
		deviceID = hello.DeviceId
		if deviceID == "" {
			deviceID = uuid.NewString()
		}
		kind = hello.Kind
		name = hello.Name
		_, err := s.pool.Exec(ctx, `INSERT INTO devices(device_id,kind,name)
		VALUES($1,$2,$3)
		ON CONFLICT (device_id) DO UPDATE SET kind=EXCLUDED.kind, name=EXCLUDED.name`, deviceID, kind, name)
		if err != nil {
			return err
		}
		s.hub.Register(deviceID, stream)
		defer s.hub.Unregister(deviceID)
	}

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if t := msg.GetTelemetry(); t != nil {
			b, _ := json.Marshal(t)
			_, _ = s.pool.Exec(ctx, `INSERT INTO events(device_id,event_type,data) VALUES($1,'telemetry',$2)`, t.DeviceId, b)
			_, _ = s.pool.Exec(ctx, `INSERT INTO device_status(device_id,last_seen,state_json)
				VALUES($1,now(),$2)
				ON CONFLICT(device_id) DO UPDATE SET last_seen=EXCLUDED.last_seen, state_json=EXCLUDED.state_json`, t.DeviceId, b)
			continue
		}
		if hb := msg.GetHeartbeat(); hb != nil {
			_, _ = s.pool.Exec(ctx, `UPDATE device_status SET last_seen=now() WHERE device_id=$1`, hb.DeviceId)
			_ = stream.Send(&iotpb.ServerMessage{Payload: &iotpb.ServerMessage_Ping{Ping: &iotpb.ServerPing{Nonce: time.Now().Format(time.RFC3339Nano)}}})
			continue
		}
		if ack := msg.GetAck(); ack != nil {
			b, _ := json.Marshal(ack)
			_, _ = s.pool.Exec(ctx, `INSERT INTO events(device_id,event_type,data) VALUES($1,'ack',$2)`, ack.DeviceId, b)
			continue
		}
		log.Printf("unhandled client message from %s", deviceID)
	}
}
