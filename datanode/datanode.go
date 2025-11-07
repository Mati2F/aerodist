package main

import (
	"context"
	"flag"
	"log"
	"net"
	"sync"

	dnpb "aerodist/datanode/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

type DataNodeServer struct {
	dnpb.UnimplementedDataNodeServer
	mu      sync.Mutex
	storage map[string]string
	port    string
}

func (d *DataNodeServer) StoreSeat(ctx context.Context, req *dnpb.SeatRequest) (*dnpb.SeatResponse, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := req.FlightId
	d.storage[key] = req.Seat
	log.Printf("[DataNode %s] Guardado vuelo %s asiento %s", d.port, req.FlightId, req.Seat)
	return &dnpb.SeatResponse{Ok: true, Message: "Guardado"}, nil
}

func (d *DataNodeServer) GetSeat(ctx context.Context, req *dnpb.SeatQuery) (*dnpb.SeatResponse, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	seat := d.storage[req.FlightId]
	log.Printf("[DataNode %s] Lectura vuelo %s => asiento %s", d.port, req.FlightId, seat)
	return &dnpb.SeatResponse{Ok: true, Seat: seat, Message: "Lectura"}, nil
}

func main() {
	port := flag.String("port", "50054", "Puerto del DataNode")
	flag.Parse()

	lis, _ := net.Listen("tcp", ":"+*port)
	s := grpc.NewServer()
	node := &DataNodeServer{storage: make(map[string]string), port: *port}
	dnpb.RegisterDataNodeServer(s, node)
	log.Printf("[DataNode] Escuchando en :%s", *port)
	s.Serve(lis)
}
