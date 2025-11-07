package main

import (
	"context"
	"log"
	"net"
	"sync"

	dnpb "aerodist/datanode/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

// =======================
// Implementación del Datanode
// =======================

type Datanode struct {
	dnpb.UnimplementedDatanodeServer
	mu      sync.Mutex
	flights map[string]*dnpb.Flight
}

func NewDatanode() *Datanode {
	return &Datanode{flights: make(map[string]*dnpb.Flight)}
}

func (d *Datanode) ApplyUpdate(ctx context.Context, req *dnpb.FlightUpdate) (*dnpb.Ack, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.flights[req.Flight.Id] = req.Flight
	log.Printf("[Datanode] Actualización: %s -> %s", req.Flight.Id, req.Flight.Status)
	return &dnpb.Ack{Ok: true, Message: "Actualización aplicada"}, nil
}

func (d *Datanode) GetFlight(ctx context.Context, req *dnpb.FlightRequest) (*dnpb.FlightResponse, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if f, ok := d.flights[req.FlightId]; ok {
		return &dnpb.FlightResponse{Flight: f}, nil
	}
	return &dnpb.FlightResponse{Flight: &dnpb.Flight{Id: req.FlightId, Status: "Desconocido"}}, nil
}

func (d *Datanode) GossipSync(ctx context.Context, req *dnpb.GossipMessage) (*dnpb.Ack, error) {
	log.Printf("[Datanode] Gossip desde %s (%d vuelos)", req.Sender, len(req.Flights))
	// TODO: mergear relojes vectoriales
	return &dnpb.Ack{Ok: true, Message: "Gossip recibido"}, nil
}

// =======================
// Punto de entrada
// =======================

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("Error al escuchar: %v", err)
	}

	s := grpc.NewServer()
	dnpb.RegisterDatanodeServer(s, NewDatanode())

	log.Println("✅ Datanode escuchando en :50053")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Error al iniciar Datanode: %v", err)
	}
}
