CREATE TABLE IF NOT EXISTS devices (
  device_id   TEXT PRIMARY KEY,
  kind        TEXT NOT NULL CHECK (kind IN ('thermostat','bulb','plug','fan')),
  name        TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS device_status (
  device_id   TEXT PRIMARY KEY REFERENCES devices(device_id) ON DELETE CASCADE,
  last_seen   TIMESTAMPTZ NOT NULL DEFAULT now(),
  state_json  JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE IF NOT EXISTS events (
  id         BIGSERIAL PRIMARY KEY,
  device_id  TEXT NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
  ts         TIMESTAMPTZ NOT NULL DEFAULT now(),
  event_type TEXT NOT NULL, -- telemetry|command|status|ack
  data       JSONB NOT NULL
);
