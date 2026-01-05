# IoT Smart Home – Go/Gin + Rust (gRPC bidi)

## Run
```bash
cp .env.example .env
docker compose up --build
```

## Test
```bash
curl http://localhost:8080/api/devices | jq
DEVICE_ID=<copy from response>
curl http://localhost:8080/api/devices/$DEVICE_ID/status | jq
curl -X POST http://localhost:8080/api/devices/$DEVICE_ID/command -H 'Content-Type: application/json' -d '{"set_bulb":{"color":"blue","brightness":60}}'
```
