# --- Build stage ---
FROM golang:1.22-alpine AS build
RUN apk add --no-cache git bash build-base protobuf
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2 \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
WORKDIR /src

# (Optional, helps in locked-down networks)
ENV GOPROXY=https://proxy.golang.org,direct

# 1) Copy sources (backend + proto)
COPY backend/ backend/
COPY proto/ proto/

# 2) Generate protobufs so the 'generated' import exists
RUN protoc -I proto --go_out=backend --go-grpc_out=backend proto/iot.proto

# 3) Resolve modules *after* generation
RUN cd backend && go mod download
# If you prefer tidy:
# RUN cd backend && go mod tidy

# 4) Build
RUN cd backend && CGO_ENABLED=0 go build -o /bin/backend

# --- Runtime ---
FROM gcr.io/distroless/base-debian12
ENV GRPC_PORT=50051 HTTP_PORT=8080
COPY --from=build /bin/backend /bin/backend
EXPOSE 8080 50051
ENTRYPOINT ["/bin/backend"]
