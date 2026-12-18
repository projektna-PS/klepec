package main

import (
    "log"
    "net"

    "klepec/internal/storage"
    pb "klepec/proto"

    "google.golang.org/grpc"
)

func main() {
    // Ustvarimo shrambo.
    store := storage.NewStore()

    // Ustvarimo gRPC strežnik.
    grpcServer := grpc.NewServer()

    // Registriramo Storage storitev.
    storageServer := storage.NewServer(store)
    pb.RegisterStorageServer(grpcServer, storageServer)

    // Odpremo omrežna vrata.
    listener, err := net.Listen("tcp", ":50052")
    if err != nil {
        log.Fatalf("Napaka pri odpiranju vrat: %v", err)
    }

    log.Println("Storage strežnik posluša na vratih 50052")

    // Zaženemo strežnik.
    if err := grpcServer.Serve(listener); err != nil {
        log.Fatalf("Napaka pri zagonu Storage strežnika: %v", err)
    }
}