package main

import (
	"context"
	"log"
	"net"

	brokerpb "aerodist/broker/proto/grpc-server/proto"
	dnpb "aerodist/datanode/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

type BrokerServer struct {
	brokerpb.UnimplementedBrokerServer
}

func (b *BrokerServer) Write(ctx context.Context, req *brokerpb.WriteRequest) (*brokerpb.WriteResponse, error) {
	log.Printf("[Broker] Recibida escritura de cliente=%s vuelo=%s asiento=%s",
		req.ClientId, req.FlightId, req.Seat)

	// lista de nodos (puedes agregar más si lo deseas)
	nodes := []string{"127.0.0.1:50054"}
	for _, addr := range nodes {
		conn, err := grpc.Dial(addr, grpc.WithInsecure())
		if err != nil {
			log.Printf("[Broker] Error conectando a DataNode %s: %v", addr, err)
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
			log.Printf("[Broker] Error escribiendo en %s: %v", addr, err)
		}
	}

	return &brokerpb.WriteResponse{Ok: true, Message: "Asiento reservado"}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50053")
	s := grpc.NewServer()
	brokerpb.RegisterBrokerServer(s, &BrokerServer{})
	log.Println("[Broker] Escuchando en :50053")
	s.Serve(lis)
}
