package gateway

import (
	"context"
	"sync"
	"time"

	"klepec/internal/routing"
	pb "klepec/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const (
	DeclareDead_deafult      = 10 * time.Second //po tem cajt bodo strezniki razglaseni za mrtve ce bo tisina
	IntervalCleanupa_deafult = 2 * time.Second
)

type Server struct {
	pb.UnimplementedGatewayServer

	mu sync.Mutex

	storage        *pb.NodeInfo
	storageConn    *grpc.ClientConn
	storageClient  pb.StorageClient        // spremenljivki namenjeni da ohranjamo povezavo med gatewayom in storage-om
	inferenceNodes map[string]*pb.NodeInfo // registrirani InferenceNode strežniki, ključ je NodeID strežnika
	lastSeen       map[string]time.Time    // cas od nazadnjega pregleda inferencnih nodeov z hearthbeatom
	hashRing       *routing.ConsistentHash

	DeclareDead time.Duration
}

func NewServer() *Server {
	return &Server{
		inferenceNodes: make(map[string]*pb.NodeInfo),
		lastSeen:       make(map[string]time.Time),
		hashRing:       routing.NewConsistentHash(nil),
		DeclareDead:    DeclareDead_deafult,
	}
}
func (s *Server) StartCleanup(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = IntervalCleanupa_deafult
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done(): // ugasne cleanup ob zaprtju gateway-a
				return
			case <-ticker.C: //sprozi signal da je interval okoli
				s.removeDeadNodes()
			}
		}
	}()
}
func (s *Server) removeDeadNodes() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	changed := false

	for id, seen := range s.lastSeen {
		if now.Sub(seen) > s.DeclareDead { //gremo cez vse last seen in gledamo ce grejo cez ns timelimit in jih pobrisemo
			delete(s.inferenceNodes, id)
			delete(s.lastSeen, id)
			changed = true
		}
	}
	if changed {
		s.rebuildRing() // v priomeru brisanj rabmo popravt razporeditev userjov
	}
}

// mora bit vedno pod kljucem !!!
func (s *Server) rebuildRing() {
	nodes := getInferenceNodes(s.inferenceNodes)
	s.hashRing = routing.NewConsistentHash(nodes) //pretvormo iz mapa v array in naredimo na aktivnih vozliscih now hashring
}

// mora bit vedno pod kljucem !!!
func (s *Server) clusterState() *pb.ClusterState {
	return &pb.ClusterState{
		Storage:        s.storage,
		InferenceNodes: getInferenceNodes(s.inferenceNodes),
	}
}
func (s *Server) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.ClusterState, error) { // ClusterState vsebuje informacije o trenutem stanju gruče
	if req == nil || req.Node == nil {
		return nil, status.Error(codes.InvalidArgument, "manjkajo podatki o vozlišču")
	}

	node := req.Node

	switch node.Type {
	case pb.NodeType_NODE_TYPE_STORAGE:
		conn, err := grpc.NewClient(
			node.Address,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			return nil, status.Errorf(codes.Unavailable, "napaka pri povezovaju s shrambo: %v", err)
		}
		s.mu.Lock()
		if s.storageConn != nil {
			_ = s.storageConn.Close()
		}
		s.storage = node
		s.storageConn = conn
		s.storageClient = pb.NewStorageClient(conn)
		state := s.clusterState()
		s.mu.Unlock()
		return state, nil

	case pb.NodeType_NODE_TYPE_INFERENCE:
		s.mu.Lock()
		defer s.mu.Unlock()

		s.inferenceNodes[node.NodeId] = node
		s.lastSeen[node.NodeId] = time.Now() //ko dodajamo no inferencni streznik je treba popravt hashing
		s.rebuildRing()
		return s.clusterState(), nil

	default:
		return nil, status.Error(codes.InvalidArgument, "neznan tip vozlišča")
	}
}
func (s *Server) Heartbeat(
	ctx context.Context,
	req *pb.HeartbeatRequest,
) (*pb.ClusterState, error) {
	if req == nil || req.NodeId == "" {
		return nil, status.Error(codes.InvalidArgument, "manjkajo node_id")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.inferenceNodes[req.NodeId]; !exists {
		return nil, status.Error(codes.NotFound, "vozlišče ni registrirano ali je bilo odstranjeno")
	}
	s.lastSeen[req.NodeId] = time.Now()
	return s.clusterState(), nil
}
func (s *Server) CreateUser(
	ctx context.Context,
	req *pb.CreateUserRequest,
) (*pb.User, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "manjka zahteva")
	}
	s.mu.Lock()
	storageClient := s.storageClient
	s.mu.Unlock()
	if storageClient == nil {
		return nil, status.Error(codes.Unavailable, "shramba še ni registrirana v state")
	}

	return storageClient.CreateUser(ctx, req)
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
	node := s.hashRing.GetNode(req.UserId)
	if node == nil {
		return nil, status.Error(codes.Unavailable, "ni mogoče določiti inferenčnega strežnika")
	}
	return &pb.ServingNodeResponse{
		Node: node,
	}, nil
}
