package main

import (
	"context"
	"log"
	"net"
	"sync"

	clientpb "aerodist/clientRYW/proto/grpc-server/proto"
	coordpb "aerodist/coordinator/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

type CoordinatorServer struct {
	coordpb.UnimplementedCoordinatorServer
	clientpb.UnimplementedClientRYWServer
	sessions sync.Map
}

func (c *CoordinatorServer) ClientWrite(ctx context.Context, req *coordpb.ClientWriteRequest) (*coordpb.ClientWriteResponse, error) {
	log.Printf("[Coordinator] Cliente %s escribe vuelo %s asiento %s", req.ClientId, req.FlightId, req.Seat)
	c.sessions.Store(req.ClientId, req.Seat)
	return &coordpb.ClientWriteResponse{Ok: true, Message: "Escritura aceptada"}, nil
}

func (c *CoordinatorServer) ClientRead(ctx context.Context, req *coordpb.ClientReadRequest) (*coordpb.ClientReadResponse, error) {
	log.Printf("[Coordinator] Cliente %s lee vuelo %s", req.ClientId, req.FlightId)
	if seat, ok := c.sessions.Load(req.ClientId); ok {
		return &coordpb.ClientReadResponse{Ok: true, Seat: seat.(string), Message: "Lectura consistente"}, nil
	}
	return &coordpb.ClientReadResponse{Ok: false, Message: "Sin registro previo"}, nil
}

func (c *CoordinatorServer) DoCheckIn(ctx context.Context, req *clientpb.CheckInRequest) (*clientpb.CheckInResponse, error) {
	log.Printf("[Coordinator] Check-in de cliente %s vuelo %s asiento %s", req.ClientId, req.FlightId, req.Seat)
	c.sessions.Store(req.ClientId, req.Seat)
	return &clientpb.CheckInResponse{Ok: true, Message: "Check-in confirmado", ConfirmedSeat: req.Seat}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("Error al escuchar: %v", err)
	}

	s := grpc.NewServer()
	server := &CoordinatorServer{}
	coordpb.RegisterCoordinatorServer(s, server)
	clientpb.RegisterClientRYWServer(s, server)

	log.Println("Coordinator escuchando en :50052 (servicios: Coordinator + ClientRYW)")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Error al iniciar Coordinator: %v", err)
	}
}
