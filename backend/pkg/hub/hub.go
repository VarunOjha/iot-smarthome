package hub

import (
	"context"
	"sync"
	iotpb "github.com/example/iot-smart-home/backend/generated"
)

type Stream interface { Send(*iotpb.ServerMessage) error }

type Hub struct {
	mu sync.RWMutex
	clients map[string]Stream // device_id -> stream
}

func New() *Hub { return &Hub{clients: make(map[string]Stream)} }

func (h *Hub) Register(deviceID string, s Stream) {
	h.mu.Lock(); defer h.mu.Unlock()
	h.clients[deviceID] = s
}
func (h *Hub) Unregister(deviceID string) { h.mu.Lock(); delete(h.clients, deviceID); h.mu.Unlock() }
func (h *Hub) Online(deviceID string) bool { h.mu.RLock(); _, ok := h.clients[deviceID]; h.mu.RUnlock(); return ok }

func (h *Hub) SendCommand(ctx context.Context, deviceID string, msg *iotpb.ServerMessage) error {
	h.mu.RLock(); s := h.clients[deviceID]; h.mu.RUnlock()
	if s == nil { return context.Canceled }
	return s.Send(msg)
}
