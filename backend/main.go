package main

import (
	"context"
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	"github.com/example/iot-smart-home/backend/pkg/api"
	"github.com/example/iot-smart-home/backend/pkg/db"
	grpcserver "github.com/example/iot-smart-home/backend/pkg/grpc/server"
	"github.com/example/iot-smart-home/backend/pkg/hub"
	iotpb "github.com/example/iot-smart-home/backend/generated"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx)
	if err != nil { log.Fatalf("db connect: %v", err) }
	if err := db.RunMigrations(ctx, pool); err != nil { log.Fatalf("migrations: %v", err) }

	h := hub.New()

	// gRPC server
	g := grpc.NewServer()
	devSrv := grpcserver.New(pool, h)
	iotpb.RegisterDeviceSyncServer(g, devSrv)
	grpcPort := getenv("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil { log.Fatalf("listen: %v", err) }
	go func(){ log.Printf("gRPC listening on :%s", grpcPort); if err := g.Serve(lis); err != nil { log.Fatal(err) } }()

	// HTTP API
	httpPort := getenv("HTTP_PORT", "8080")
	r := gin.Default()
	api.New(pool, h).Routes(r)
	log.Printf("HTTP listening on :%s", httpPort)
	if err := r.Run(":"+httpPort); err != nil { log.Fatal(err) }
}

func getenv(k, d string) string { if v := os.Getenv(k); v != "" { return v }; return d }
