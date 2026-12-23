package main

import (
	"context"
	"log"
	"net"
	"time"

	"klepec/internal/gateway"
	pb "klepec/proto"

	"google.golang.org/grpc"
)

func main() {
	// Ustvarimo Gateway strežnik.
	gatewayServer := gateway.NewServer()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gatewayServer.StartCleanup(ctx, 2*time.Second)

	// Ustvarimo gRPC strežnik.
	grpcServer := grpc.NewServer()

	// Registriramo Gateway storitev.
	pb.RegisterGatewayServer(grpcServer, gatewayServer)

	// Odpremo omrežna vrata.
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Napaka pri odpiranju vrat: %v", err)
	}

	log.Println("Gateway strežnik posluša na vratih 50051")

	// Zaženemo strežnik.
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Napaka pri zagonu Gateway strežnika: %v", err)
	}
}
