# --- Build ---
FROM rust:1.79-bullseye AS build
WORKDIR /app
COPY devices/ devices/
COPY proto/ proto/
WORKDIR /app/devices
RUN cargo build --release

# --- Runtime ---
FROM debian:bookworm-slim
ENV RUST_LOG=info GRPC_ADDR=http://backend:50051 REPLICAS=1
COPY --from=build /app/devices/target/release/devices /bin/devices
ENTRYPOINT ["/bin/devices"]
