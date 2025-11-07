package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	conspb "aerodist/consensus/proto/grpc-server/proto"
	coordpb "aerodist/coordinator/proto/grpc-server/proto"
	dnpb "aerodist/datanode/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

type CoordinatorServer struct {
	coordpb.UnimplementedCoordinatorServer
	sessions sync.Map // clientID -> dataNodeAddr
}

func (c *CoordinatorServer) DoCheckIn(ctx context.Context, req *coordpb.CheckInRequest) (*coordpb.CheckInResponse, error) {
	log.Printf("[Coordinator] Check-in de %s (%s, asiento %s)", req.ClientId, req.FlightId, req.Seat)

	conn, err := grpc.Dial("127.0.0.1:50053", grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("Error conectando a Consensus: %v", err)
	}
	defer conn.Close()

	consClient := conspb.NewConsensusClient(conn)
	result, err := consClient.Propose(ctx, &conspb.ConsensusProposal{
		ClientId: req.ClientId,
		FlightId: req.FlightId,
		Seat:     req.Seat,
	})
	if err != nil {
		return nil, fmt.Errorf("Error en propuesta: %v", err)
	}

	if result.Ok {
		c.sessions.Store(req.ClientId, "127.0.0.1:50054") // afinidad P1→DN1
		log.Printf("[Coordinator] Afinidad registrada: %s → %s", req.ClientId, "127.0.0.1:50054")
		return &coordpb.CheckInResponse{
			Ok:            true,
			ConfirmedSeat: req.Seat,
			Message:       "Check-in confirmado",
		}, nil
	}

	return &coordpb.CheckInResponse{Ok: false, Message: "Error en replicación"}, nil
}

func (c *CoordinatorServer) GetBoardingPass(ctx context.Context, req *coordpb.BoardingPassRequest) (*coordpb.BoardingPassResponse, error) {
	log.Printf("[Coordinator] GetBoardingPass de %s (%s)", req.ClientId, req.FlightId)

	addr, ok := c.sessions.Load(req.ClientId)
	if !ok {
		return &coordpb.BoardingPassResponse{Ok: false, Message: "Cliente sin sesión"}, nil
	}

	conn, err := grpc.Dial(addr.(string), grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("Error conectando al DataNode: %v", err)
	}
	defer conn.Close()

	client := dnpb.NewDataNodeClient(conn)
	resp, err := client.GetSeat(ctx, &dnpb.SeatQuery{FlightId: req.FlightId})
	if err != nil {
		return nil, fmt.Errorf("Error en lectura: %v", err)
	}

	return &coordpb.BoardingPassResponse{
		Ok:      true,
		Seat:    resp.Seat,
		Message: "Read Your Writes garantizado",
	}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50052")
	s := grpc.NewServer()
	coordpb.RegisterCoordinatorServer(s, &CoordinatorServer{})
	log.Println("[Coordinator] Escuchando en :50052")
	s.Serve(lis)
}
