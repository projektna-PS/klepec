package gateway

import (
    "sync"
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

    pb "klepec/proto"
)

type Server struct {
    pb.UnimplementedGatewayServer

    mu sync.Mutex

    storage *pb.NodeInfo
    inferenceNodes map[string]*pb.NodeInfo			// registrirani InferenceNode strežniki, ključ je naslov strežnika
}

func NewServer() *Server {
    return &Server{
        inferenceNodes: make(map[string]*pb.NodeInfo),
    }
}

func (s *Server) Register(
    ctx context.Context,
    req *pb.RegisterRequest,
) (*pb.ClusterState, error) {						// ClusterState vsebuje informacije o trenutem stanju gruče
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