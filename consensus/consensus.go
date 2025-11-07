package main

import (
	"context"
	"log"
	"net"

	conspb "aerodist/consensus/proto/grpc-server/proto"
	dnpb "aerodist/datanode/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

type ConsensusServer struct {
	conspb.UnimplementedConsensusServer
}

func (c *ConsensusServer) Propose(ctx context.Context, req *conspb.ConsensusProposal) (*conspb.ConsensusResult, error) {
	log.Printf("[Consensus] Propuesta: vuelo=%s asiento=%s cliente=%s", req.FlightId, req.Seat, req.ClientId)

	nodeAddrs := []string{"127.0.0.1:50054", "127.0.0.1:50055"}
	success := true

	for _, addr := range nodeAddrs {
		conn, err := grpc.Dial(addr, grpc.WithInsecure())
		if err != nil {
			log.Printf("[Consensus] Error conectando a %s: %v", addr, err)
			success = false
			continue
		}
		client := dnpb.NewDataNodeClient(conn)
		_, err = client.StoreSeat(ctx, &dnpb.SeatRequest{
			ClientId: req.ClientId,
			FlightId: req.FlightId,
			Seat:     req.Seat,
		})
		conn.Close()
		if err != nil {
			log.Printf("[Consensus] Falla en %s: %v", addr, err)
			success = false
		}
	}

	if success {
		return &conspb.ConsensusResult{Ok: true, Message: "Replicado"}, nil
	}
	return &conspb.ConsensusResult{Ok: false, Message: "Fallo en replicación"}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50053")
	s := grpc.NewServer()
	conspb.RegisterConsensusServer(s, &ConsensusServer{})
	log.Println("[Consensus] Escuchando en :50053")
	s.Serve(lis)
}
