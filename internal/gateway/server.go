package gateway

import (
	"context"
	"sync"

	"klepec/internal/routing"
	pb "klepec/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedGatewayServer

	mu sync.Mutex

	storage        *pb.NodeInfo
	inferenceNodes map[string]*pb.NodeInfo // registrirani InferenceNode strežniki, ključ je NodeID strežnika
}

func NewServer() *Server {
	return &Server{
		inferenceNodes: make(map[string]*pb.NodeInfo),
	}
}

func (s *Server) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.ClusterState, error) { // ClusterState vsebuje informacije o trenutem stanju gruče
	if req == nil || req.Node == nil {
		return nil, status.Error(codes.InvalidArgument, "manjkajo podatki o vozlišču")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	node := req.Node

	switch node.Type {
	case pb.NodeType_NODE_TYPE_STORAGE:
		s.storage = node

	case pb.NodeType_NODE_TYPE_INFERENCE:
		s.inferenceNodes[node.NodeId] = node

	default:
		return nil, status.Error(codes.InvalidArgument, "neznan tip vozlišča")
	}

	return &pb.ClusterState{
		Storage:        s.storage,
		InferenceNodes: getInferenceNodes(s.inferenceNodes),
	}, nil
}

func getInferenceNodes(nodes map[string]*pb.NodeInfo) []*pb.NodeInfo {
	result := make([]*pb.NodeInfo, 0, len(nodes))

	for _, node := range nodes {
		result = append(result, node)
	}

	return result
}

// GetServingNode določi inferenčni strežnik za posameznega uporabnika.
func (s *Server) GetServingNode(
	ctx context.Context,
	req *pb.ServingNodeRequest,
) (*pb.ServingNodeResponse, error) {

	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "manjka zahtevek")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.inferenceNodes) == 0 {
		return nil, status.Error(
			codes.Unavailable,
			"ni registriranih inferenčnih strežnikov",
		)
	}

	// Pripravimo seznam registriranih inferenčnih strežnikov.
	nodes := getInferenceNodes(s.inferenceNodes)

	// Uporabimo skupno implementacijo consistent hashinga.
	hashRing := routing.NewConsistentHash(nodes)

	// Poiščemo vozlišče, ki je odgovorno za uporabnika.
	node := hashRing.GetNode(req.UserId)

	if node == nil {
		return nil, status.Error(
			codes.Unavailable,
			"ni mogoče določiti inferenčnega strežnika",
		)
	}

	return &pb.ServingNodeResponse{
		Node: node,
	}, nil
}
