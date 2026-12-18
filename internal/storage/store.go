
package storage

import (
	"fmt"
	"sync"
	"time"

	pb "klepec/proto"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// Store hrani vse podatke v delovnem pomnilniku.
type Store struct {
	mu sync.Mutex					// Zaščita dostopa do vseh polj.

	nextUserID int64

	users map[int64]*UserData

	// Zapisi o že obdelanih zahtevah.
	createRequests map[string]int64
	appendRequests map[string]AppendResult
	resetRequests  map[string]int64
}

// Podatki posameznega uporabnika.
type UserData struct {
	user        *pb.User
	turns       []*pb.Turn
	nextSeq     int64
	totalTokens int64
}

// Rezultat že obdelanega AppendTurn zahtevka.
type AppendResult struct {
	turn  *pb.Turn
	usage *pb.TokenUsage
}

// NewStore ustvari prazno shrambo.
func NewStore() *Store {
	return &Store{
		nextUserID:     1,
		users:          make(map[int64]*UserData),
		createRequests: make(map[string]int64),
		appendRequests: make(map[string]AppendResult),
		resetRequests:  make(map[string]int64),
	}
}


func (s *Store) CreateUser(name string, requestID string) (*pb.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Preverimo, ali smo zahtevek že obdelali.
	if userID, exists := s.createRequests[requestID]; exists {
		return s.users[userID].user, nil
	}

	// Ustvarimo novega uporabnika.
	user := &pb.User{
		Id:   s.nextUserID,
		Name: name,
	}

	s.users[user.Id] = &UserData{
		user:    user,
		turns:   make([]*pb.Turn, 0),
		nextSeq: 1,
	}

	// Shranimo povezavo med zahtevkom in uporabnikom.
	s.createRequests[requestID] = user.Id

	s.nextUserID++

	return user, nil
}


func (s *Store) AppendTurn(
	userID int64,
	requestID string,
	userText string,
	assistantText string,
	promptTokens int32,
	answerTokens int32,
) (*pb.Turn, *pb.TokenUsage, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Preverimo, ali uporabnik obstaja.
	userData, exists := s.users[userID]
	if !exists {
		return nil, nil, false, fmt.Errorf("uporabnik z ID %d ne obstaja", userID)
	}

	// Preverimo, ali smo zahtevek že obdelali.
	if result, exists := s.appendRequests[requestID]; exists {
		return result.turn, result.usage, true, nil
	}

	// Ustvarimo nov obrat pogovora.
	turn := &pb.Turn{
		Seq:           userData.nextSeq,
		UserText:      userText,
		AssistantText: assistantText,
		CreatedAt:     timestamppb.New(time.Now()),
	}

	// Shranimo obrat.
	userData.turns = append(userData.turns, turn)
	userData.nextSeq++

	// Posodobimo porabo žetonov.
	turnTokens := int64(promptTokens) + int64(answerTokens)
	userData.totalTokens += turnTokens

	usage := &pb.TokenUsage{
		PromptTokens: promptTokens,
		AnswerTokens: answerTokens,
		TotalTokens:  userData.totalTokens,
	}

	// Zapomnimo si rezultat zaradi morebitnega ponovljenega zahtevka.
	s.appendRequests[requestID] = AppendResult{
		turn:  turn,
		usage: usage,
	}

	return turn, usage, false, nil
}

func (s *Store) GetHistory(userID int64) ([]*pb.Turn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	userData, exists := s.users[userID]
	if !exists {
		return nil, fmt.Errorf("uporabnik z ID %d ne obstaja", userID)
	}

	// Vrnemo kopijo seznama obratov.
	turns := make([]*pb.Turn, len(userData.turns))
	copy(turns, userData.turns)								//kopiramo zato da klicatelj ne more spreminjati originalnega seznama

	return turns, nil
}

func (s *Store) ResetConversation(userID int64, requestID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	userData, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("uporabnik z ID %d ne obstaja", userID)
	}
	
	// Preverimo, ali smo zahtevek že obdelali.
	if _, exists := s.resetRequests[requestID]; exists {
		return nil // Zahtevek je že bil obdelan, vrnemo brez napake.
	}

	// Izbrisemo samo zgodovino pogovora, ne pa tudi uporabnika
	userData.turns = make([]*pb.Turn, 0)
	// Zapomnimo si, da je bil zahtevek obdelan.
	s.resetRequests[requestID] = userID

	return nil
}