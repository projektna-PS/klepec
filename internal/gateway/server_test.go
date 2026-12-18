package gateway

import (
	"context"
	"testing"

	pb "klepec/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetServingNode(t *testing.T) {
	server := NewServer()

	// Registriramo dva inferenčna strežnika.
	nodes := []*pb.NodeInfo{
		{
			NodeId:  "inference-1",
			Address: "localhost:5001",
			Type:    pb.NodeType_NODE_TYPE_INFERENCE,
		},
		{
			NodeId:  "inference-2",
			Address: "localhost:5002",
			Type:    pb.NodeType_NODE_TYPE_INFERENCE,
		},
	}

	for _, node := range nodes {
		_, err := server.Register(context.Background(), &pb.RegisterRequest{
			Node: node,
		})
		if err != nil {
			t.Fatalf("registracija vozlišča ni uspela: %v", err)
		}
	}

	// Preverimo izbiro vozlišča za uporabnika.
	req := &pb.ServingNodeRequest{
		UserId: 1,
	}

	first, err := server.GetServingNode(context.Background(), req)
	if err != nil {
		t.Fatalf("GetServingNode je vrnil napako: %v", err)
	}

	if first.Node == nil {
		t.Fatal("GetServingNode ni vrnil vozlišča")
	}

	// Ponovimo zahtevek za istega uporabnika.
	second, err := server.GetServingNode(context.Background(), req)
	if err != nil {
		t.Fatalf("ponovljen GetServingNode je vrnil napako: %v", err)
	}

	// Isti uporabnik mora biti dodeljen istemu vozlišču.
	if first.Node.NodeId != second.Node.NodeId {
		t.Errorf(
			"uporabnik je bil dodeljen različnima vozliščema: %s in %s",
			first.Node.NodeId,
			second.Node.NodeId,
		)
	}
}

func TestGetServingNodeWithoutInferenceNodes(t *testing.T) {
	server := NewServer()

	_, err := server.GetServingNode(
		context.Background(),
		&pb.ServingNodeRequest{UserId: 1},
	)

	if status.Code(err) != codes.Unavailable {
		t.Errorf("pričakovana koda Unavailable, dobili smo: %v", err)
	}
}

func TestGetServingNodeNilRequest(t *testing.T) {
	server := NewServer()

	_, err := server.GetServingNode(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("pričakovana koda InvalidArgument, dobili smo: %v", err)
	}
}