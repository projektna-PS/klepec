
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"time"

	"klepec/internal/storage"
	pb "klepec/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Zastavice pri vnosu v ukazni vrstici.
	gatewayAddr := flag.String("gateway", "", "Naslov Gateway strežnika")
	listenAddr := flag.String("listen", ":50052", "Naslov za poslušanje Storage strežnika")
	advertiseAddr := flag.String("advertise", "localhost:50052", "Naslov Storage za druga vozlišča")
	flag.Parse()

	if *gatewayAddr == "" {
		log.Fatal("Manjka naslov Gateway. Uporabi -gateway")
	}

	// Povežemo se z Gateway strežnikom.
	conn, err := grpc.NewClient(
		*gatewayAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Napaka pri povezavi z Gateway: %v", err)
	}
	defer conn.Close()

	// Ustvarimo Gateway odjemalca.
	gatewayClient := pb.NewGatewayClient(conn)

	// Pripravimo podatke o Storage vozlišču.
	node := &pb.NodeInfo{
		NodeId:  "storage-1",
		Address: *advertiseAddr,
		Type:    pb.NodeType_NODE_TYPE_STORAGE,
	}

	// Registriramo Storage pri Gatewayu.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = gatewayClient.Register(ctx, &pb.RegisterRequest{
		Node: node,
	})
	if err != nil {
		log.Fatalf("Registracija pri Gateway ni uspela: %v", err)
	}

	log.Println("Storage se je uspešno registriral pri Gatewayu")

	// Ustvarimo shrambo.
	store := storage.NewStore()

	// Ustvarimo gRPC strežnik.
	grpcServer := grpc.NewServer()

	// Registriramo Storage storitev.
	storageServer := storage.NewServer(store)
	pb.RegisterStorageServer(grpcServer, storageServer)

	// Odpremo omrežna vrata.
	listener, err := net.Listen("tcp", *listenAddr)
	if err != nil {
		log.Fatalf("Napaka pri odpiranju vrat: %v", err)
	}

	log.Printf("Storage strežnik posluša na naslovu %s", *listenAddr)
	log.Printf("Naslov Gateway strežnika: %s", *gatewayAddr)

	// Zaženemo strežnik.
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Napaka pri zagonu Storage strežnika: %v", err)
	}
}
