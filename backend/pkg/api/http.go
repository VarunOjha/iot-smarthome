package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	iotpb "github.com/example/iot-smart-home/backend/generated"
	"github.com/example/iot-smart-home/backend/pkg/hub"
)

type APIServer struct { pool *pgxpool.Pool; hub *hub.Hub }
func New(pool *pgxpool.Pool, h *hub.Hub) *APIServer { return &APIServer{pool: pool, hub: h} }

func (a *APIServer) Routes(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context){ c.String(200, "ok") })
	r.GET("/api/devices", a.listDevices)
	r.GET("/api/devices/:id/status", a.getStatus)
	r.POST("/api/devices/:id/command", a.sendCommand)
}

func (a *APIServer) listDevices(c *gin.Context) {
	rows, err := a.pool.Query(c, `SELECT device_id, kind, name, created_at FROM devices ORDER BY created_at DESC`)
	if err != nil { c.JSON(500, gin.H{"error": err.Error()}); return }
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id, kind, name string; var created string
		_ = rows.Scan(&id, &kind, &name, &created)
		out = append(out, gin.H{"device_id": id, "kind": kind, "name": name, "created_at": created, "online": a.hub.Online(id)})
	}
	c.JSON(200, out)
}

func (a *APIServer) getStatus(c *gin.Context) {
	id := c.Param("id")
	var stateJSON []byte
	err := a.pool.QueryRow(c, `SELECT state_json FROM device_status WHERE device_id=$1`, id).Scan(&stateJSON)
	if err != nil { c.JSON(404, gin.H{"error": "not found"}); return }
	var v any; _ = json.Unmarshal(stateJSON, &v)
	c.JSON(http.StatusOK, v)
}

// Body accepts one of: set_bulb,set_plug,set_fan,set_thermostat
func (a *APIServer) sendCommand(c *gin.Context) {
	id := c.Param("id")
	var raw map[string]any
	if err := c.BindJSON(&raw); err != nil { c.JSON(400, gin.H{"error":"invalid json"}); return }
	var msg *iotpb.ServerMessage
	if v, ok := raw["set_bulb"]; ok {
		b, _ := json.Marshal(v); var s iotpb.BulbState; _ = json.Unmarshal(b, &s)
		msg = &iotpb.ServerMessage{Payload: &iotpb.ServerMessage_Command{Command: &iotpb.Command{DeviceId: id, Ref: "cmd-bulb", DesiredState: &iotpb.Command_SetBulb{SetBulb: &s}}}}
	} else if v, ok := raw["set_plug"]; ok {
		b, _ := json.Marshal(v); var s iotpb.PlugState; _ = json.Unmarshal(b, &s)
		msg = &iotpb.ServerMessage{Payload: &iotpb.ServerMessage_Command{Command: &iotpb.Command{DeviceId: id, Ref: "cmd-plug", DesiredState: &iotpb.Command_SetPlug{SetPlug: &s}}}}
	} else if v, ok := raw["set_fan"]; ok {
		b, _ := json.Marshal(v); var s iotpb.FanState; _ = json.Unmarshal(b, &s)
		msg = &iotpb.ServerMessage{Payload: &iotpb.ServerMessage_Command{Command: &iotpb.Command{DeviceId: id, Ref: "cmd-fan", DesiredState: &iotpb.Command_SetFan{SetFan: &s}}}}
	} else if v, ok := raw["set_thermostat"]; ok {
		b, _ := json.Marshal(v); var s iotpb.ThermostatState; _ = json.Unmarshal(b, &s)
		msg = &iotpb.ServerMessage{Payload: &iotpb.ServerMessage_Command{Command: &iotpb.Command{DeviceId: id, Ref: "cmd-thermo", DesiredState: &iotpb.Command_SetThermostat{SetThermostat: &s}}}}
	} else {
		c.JSON(400, gin.H{"error":"provide one of set_bulb|set_plug|set_fan|set_thermostat"}); return
	}
	if err := a.hub.SendCommand(c, id, msg); err != nil { c.JSON(409, gin.H{"error":"device offline or unavailable"}); return }
	c.JSON(202, gin.H{"status":"queued"})
}
