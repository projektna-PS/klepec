package storage

import (
    "context"

    pb "klepec/proto"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
    pb.UnimplementedStorageServer				// zahtevano osnovno implementacijo gRPC vmesnika
    store *Store
}

func NewServer(store *Store) *Server {
    return &Server{
        store: store,
    }
}

func (s *Server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "prazna zahteva")
	}

	user, err := s.store.CreateUser(req.Name, req.RequestId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return user, nil
}

func (s *Server) AppendTurn(
    ctx context.Context,
    req *pb.AppendTurnRequest,
) (*pb.AppendTurnResponse, error) {
    if req == nil {
        return nil, status.Error(codes.InvalidArgument, "prazna zahteva")
    }

    turn, usage, duplicate, err := s.store.AppendTurn(
        req.UserId,
        req.RequestId,
        req.UserText,
        req.AssistantText,
        req.PromptTokens,
        req.AnswerTokens,
    )

    if err != nil {
        return nil, status.Error(codes.NotFound, err.Error())
    }

    return &pb.AppendTurnResponse{
        Turn:      turn,
        Usage:     usage,
        Duplicate: duplicate,
    }, nil
}

func (s *Server) GetHistory(
    ctx context.Context,
    req *pb.GetHistoryRequest,
) (*pb.GetHistoryResponse, error) {
    if req == nil {
        return nil, status.Error(codes.InvalidArgument, "prazna zahteva")
    }

    turns, err := s.store.GetHistory(req.UserId)
    if err != nil {
        return nil, status.Error(codes.NotFound, err.Error())
    }

    return &pb.GetHistoryResponse{
        Turns: turns,
    }, nil
}

func (s *Server) ResetConversation(
	ctx context.Context,
	req *pb.ResetConversationRequest,
) (*emptypb.Empty, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "prazna zahteva")
	}

	err := s.store.ResetConversation(req.UserId, req.RequestId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &emptypb.Empty{}, nil
}