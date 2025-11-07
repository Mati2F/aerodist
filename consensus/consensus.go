package main

import (
	"context"
	"log"
	"net"
	"sync"

	cpb "aerodist/consensus/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

// =======================
// Implementación del nodo de consenso
// =======================

type ConsensusNode struct {
	cpb.UnimplementedConsensusNodeServer
	mu     sync.Mutex
	leader string
	term   int64
	logs   []*cpb.LogEntry
}

func NewConsensusNode() *ConsensusNode {
	return &ConsensusNode{leader: "node1"}
}

func (c *ConsensusNode) Propose(ctx context.Context, req *cpb.ConsensusProposal) (*cpb.ConsensusResult, error) {
	log.Printf("[Consensus] Propuesta: %s → %s", req.Resource, req.AssignedTo)
	// TODO: replicar propuesta y alcanzar quorum
	return &cpb.ConsensusResult{Committed: true, Leader: c.leader, Message: "Propuesta aceptada"}, nil
}

func (c *ConsensusNode) AppendEntries(ctx context.Context, req *cpb.AppendEntriesRequest) (*cpb.AppendEntriesResponse, error) {
	log.Printf("[Consensus] AppendEntries (%d entradas)", len(req.Entries))
	return &cpb.AppendEntriesResponse{Success: true, Term: c.term}, nil
}

func (c *ConsensusNode) RequestVote(ctx context.Context, req *cpb.RequestVoteRequest) (*cpb.RequestVoteResponse, error) {
	log.Printf("[Consensus] Voto solicitado por %s", req.CandidateId)
	return &cpb.RequestVoteResponse{VoteGranted: true, Term: req.Term}, nil
}

// =======================
// Punto de entrada
// =======================

func main() {
	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("Error al escuchar: %v", err)
	}

	s := grpc.NewServer()
	cpb.RegisterConsensusNodeServer(s, NewConsensusNode())

	log.Println("✅ Consensus Node escuchando en :50054")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Error al iniciar Consensus Node: %v", err)
	}
}
