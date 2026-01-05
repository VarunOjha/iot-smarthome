CREATE INDEX IF NOT EXISTS idx_events_device_ts ON events(device_id, ts DESC);
