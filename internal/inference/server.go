package inference

import (
	"context"
	"fmt"
	"klepec/internal/routing"
	pb "klepec/proto"
	"log"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// testna arhitektura da vidm ce vse skp dela preden dajem notr celotno stvar z llama
type Generator interface {
	Generate(ctx context.Context, userID int64, history []*pb.Turn, text string) (reply string, promptTokens int32, answerTokens int32, err error)
}
type testGenerator struct{}

func (t *testGenerator) Generate(ctx context.Context, userID int64, history []*pb.Turn, text string) (string, int32, int32, error) {
	reply := fmt.Sprintf("[Majstr: %d]test odgovor na vprasanje %s (skupno turnov : %d)", userID, text, len(history))
	return reply, int32(len(text)), int32(len(reply)), nil
}

type Server struct {
	pb.UnimplementedChatServiceServer
	nodeID    string
	address   string
	generator Generator
	mu        sync.Mutex
	//
	storageAddr   string
	storageConn   *grpc.ClientConn // tu mamo isto kokr pr gatewayu da drzimo eno in isto povezavo lah
	storageClient pb.StorageClient
	//
	gatewayConn   *grpc.ClientConn
	gatewayClient pb.GatewayClient
	//
	hashRing       *routing.ConsistentHash
	inferenceNodes []*pb.NodeInfo
	usermu         sync.Mutex
	users          map[int64]pb.ChatService_ConnectServer
}

func NewServer(nodeID, address string, gen Generator) *Server {
	if gen == nil {
		gen = &testGenerator{}
	}
	return &Server{
		nodeID:    nodeID,
		address:   address,
		generator: gen,
		hashRing:  routing.NewConsistentHash(nil),
		users:     make(map[int64]pb.ChatService_ConnectServer),
	}

}

// povezemo na gateway ga registriramo na gateway vzpostavmo povezave in updateamo clusterstate za pravi hashing
func (s *Server) ConnectToGateway(ctx context.Context, gatewayAddr string) error {
	conn, err := grpc.NewClient(
		gatewayAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("napaka pri povezovanju streznikka na gateway:%w", err)
	}
	client := pb.NewGatewayClient(conn)
	state, err := client.Register(ctx, &pb.RegisterRequest{
		Node: &pb.NodeInfo{
			NodeId:  s.nodeID,
			Address: s.address,
			Type:    pb.NodeType_NODE_TYPE_INFERENCE,
		},
	})
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("napaka pri registraciji streznikka na gateway:%w", err)
	}
	s.mu.Lock()
	s.gatewayConn = conn
	s.gatewayClient = client
	s.mu.Unlock()
	s.applyClusterState(state)
	return nil

}
func (s *Server) StartHeartbeat(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				s.sendHeartbeat(ctx)
			}
		}
	}()
}
func (s *Server) sendHeartbeat(ctx context.Context) {
	s.mu.Lock()
	gw := s.gatewayClient
	s.mu.Unlock()
	if gw == nil {
		return
	}
	state, err := gw.Heartbeat(ctx, &pb.HeartbeatRequest{
		NodeId: s.nodeID,
	})
	if err != nil {
		log.Printf("[%s] napaka pri poslijanju hearthbeta %v", s.nodeID, err)
		return
	}
	s.applyClusterState(state)
}

// dodamo nove streznike ce so in porpravmo povezave ce smo kksne zamenjal da staro skenslamo pa ta novo shranmo
func (s *Server) applyClusterState(state *pb.ClusterState) {
	if state == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inferenceNodes = state.InferenceNodes
	s.hashRing = routing.NewConsistentHash(state.InferenceNodes)
	if state.Storage != nil && state.Storage.Address != "" && state.Storage.Address != s.storageAddr {
		conn, err := grpc.NewClient(
			state.Storage.Address,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			log.Printf("[%s] napaka pri povezovanju na shrambo med updateanjem clsterja %v", s.nodeID, err)
			return
		}
		if s.storageConn != nil {
			_ = s.storageConn.Close()
		}
		s.storageAddr = state.Storage.Address
		s.storageConn = conn
		s.storageClient = pb.NewStorageClient(conn)
		log.Printf("[%s] mamo povezavo na shrambo %s", s.nodeID, s.storageAddr)
	}
}

// za simulacijo breakdownov
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.storageConn != nil {
		_ = s.storageConn.Close()
	}
	if s.gatewayConn != nil {
		_ = s.gatewayConn.Close()
	}
	// prekinemo vse connectione in to lah pol zaznamo na heartbeat-u
}
func (s *Server) HashCheck(userID int64) error {
	s.mu.Lock()
	node := s.hashRing.GetNode(userID)
	s.mu.Unlock()

	if node == nil {
		return status.Errorf(codes.Unavailable, "ni vozlisc na obrocu")
	}
	if node.NodeId != s.nodeID {
		return status.Errorf(codes.FailedPrecondition, "ni bil mislen streznik %s za tega uporabnika ampak streznik %s", s.nodeID, node.NodeId)
	}
	return nil
}
func (s *Server) getStorageClient() (pb.StorageClient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.storageClient == nil {
		return nil, status.Error(codes.Unavailable, "shramba še ni na voljo")
	}
	return s.storageClient, nil
}
func (s *Server) Connect(req *pb.ConnectRequest, stream pb.ChatService_ConnectServer) error {
	if req == nil {
		return status.Errorf(codes.InvalidArgument, "ne dobivam requesta")
	}
	if err := s.HashCheck(req.UserId); err != nil {
		return err
	}
	s.usermu.Lock()
	s.users[req.UserId] = stream
	s.usermu.Unlock()

	defer func() {
		s.usermu.Lock()
		delete(s.users, req.UserId)
		s.usermu.Unlock()
	}()
	if err := stream.Send(&pb.ConversationEvent{
		Event: &pb.ConversationEvent_Connected{
			Connected: &emptypb.Empty{},
		},
	}); err != nil {
		return err
	}
	<-stream.Context().Done()
	return nil
}
func (s *Server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	if req == nil || req.Text == "" {
		return nil, status.Errorf(codes.InvalidArgument, "manjka message")
	}
	if err := s.HashCheck(req.UserId); err != nil {
		return nil, err
	}
	storage, err := s.getStorageClient()
	if err != nil {
		return nil, err
	}
	//dobimo zgodovino pogovora
	histResp, err := storage.GetHistory(ctx, &pb.GetHistoryRequest{UserId: req.UserId})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "ni blo prejete zgodovine pogovora -> %v", err)
	}
	//dobimo reply od LLM-a
	replyText, promptTokens, answerTokens, err := s.generator.Generate(ctx, req.UserId, histResp.Turns, req.Text)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "ni blo odgovora od LLM-a -> %v", err)
	}
	//updateamo shrambo z zadnjim turnom
	appendResp, err := storage.AppendTurn(ctx, &pb.AppendTurnRequest{
		UserId:        req.UserId,
		RequestId:     req.RequestId,
		UserText:      req.Text,
		AssistantText: replyText,
		PromptTokens:  promptTokens,
		AnswerTokens:  answerTokens,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "napaka pr shranjevanju turna -> %v", err)
	}
	//posljemo userju turnappend
	if !appendResp.Duplicate {
		s.usermu.Lock()
		stream, ok := s.users[req.UserId]
		s.usermu.Unlock()
		if ok {
			if err := stream.Send(&pb.ConversationEvent{
				Event: &pb.ConversationEvent_TurnAppended{
					TurnAppended: appendResp.Turn,
				},
			}); err != nil {
				log.Printf("[%s] napaka k smo posilal na stream %d in sicer -> %v", s.nodeID, req.UserId, err)
			}
		}
	}
	return &pb.SendMessageResponse{
		Turn:  appendResp.Turn,
		Usage: appendResp.Usage,
	}, nil
}
func (s *Server) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryResponse, error) {
	if req == nil {
		return nil, status.Errorf(codes.InvalidArgument, "manjka zahteva v req")
	}
	if err := s.HashCheck(req.UserId); err != nil {
		return nil, err
	}
	storage, err := s.getStorageClient()
	if err != nil {
		return nil, err
	}
	return storage.GetHistory(ctx, req)
}
func (s *Server) ResetConversation(ctx context.Context, req *pb.ResetConversationRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, status.Errorf(codes.InvalidArgument, "manjka zahteva v req")
	}
	if err := s.HashCheck(req.UserId); err != nil {
		return nil, err
	}
	storage, err := s.getStorageClient()
	if err != nil {
		return nil, err
	}
	if _, err := storage.ResetConversation(ctx, req); err != nil {
		return nil, err
	}
	s.usermu.Lock()
	stream, ok := s.users[req.UserId]
	s.usermu.Unlock()
	if ok {
		if err := stream.Send(&pb.ConversationEvent{
			Event: &pb.ConversationEvent_Reset_{
				Reset_: &emptypb.Empty{},
			},
		}); err != nil {
			log.Printf("[%s] Napaka pri resetiranju za %d -> %v", s.nodeID, req.UserId, err)
		}
	}
	return &emptypb.Empty{}, nil
}
