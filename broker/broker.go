package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"

	clientmrpb "aerodist/clientMR/proto/grpc-server/proto"
	coordpb "aerodist/coordinator/proto/grpc-server/proto"
)

// BrokerServer implementa el servicio gRPC ClientMRServer
type BrokerServer struct {
	clientmrpb.UnimplementedClientMRServer
}

// DoMonotonicRead implementa la lectura monótona del cliente MR
func (b *BrokerServer) DoMonotonicRead(ctx context.Context, req *clientmrpb.MonotonicReadRequest) (*clientmrpb.MonotonicReadResponse, error) {
	log.Printf("[Broker] Cliente %s solicita lectura monótona del vuelo %s", req.ClientId, req.FlightId)

	// Conectarse al Coordinator
	conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
	if err != nil {
		log.Printf("[Broker] Error al conectar con Coordinator: %v", err)
		return nil, err
	}
	defer conn.Close()

	coordClient := coordpb.NewCoordinatorClient(conn)

	// Reenvía la solicitud al Coordinator
	resp, err := coordClient.ClientRead(ctx, &coordpb.ClientReadRequest{
		ClientId: req.ClientId,
		FlightId: req.FlightId,
	})
	if err != nil {
		log.Printf("[Broker] Error en lectura del Coordinator: %v", err)
		return nil, err
	}

	log.Printf("[Broker] Respuesta del Coordinator: asiento %s (%s)", resp.Seat, resp.Message)

	return &clientmrpb.MonotonicReadResponse{
		Ok:      resp.Ok,
		Seat:    resp.Seat,
		Message: fmt.Sprintf("Lectura monótona desde Broker: %s", resp.Message),
	}, nil
}

// DoMonotonicWrite implementa la escritura monótona del cliente MR
func (b *BrokerServer) DoMonotonicWrite(ctx context.Context, req *clientmrpb.MonotonicWriteRequest) (*clientmrpb.MonotonicWriteResponse, error) {
	log.Printf("[Broker] Cliente %s solicita escritura monótona: vuelo %s asiento %s",
		req.ClientId, req.FlightId, req.Seat)

	// Conectarse al Coordinator
	conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
	if err != nil {
		log.Printf("[Broker] Error al conectar con Coordinator: %v", err)
		return nil, err
	}
	defer conn.Close()

	coordClient := coordpb.NewCoordinatorClient(conn)

	// Reenvía la escritura al Coordinator
	resp, err := coordClient.ClientWrite(ctx, &coordpb.ClientWriteRequest{
		ClientId:  req.ClientId,
		RequestId: req.RequestId,
		FlightId:  req.FlightId,
		Seat:      req.Seat,
	})
	if err != nil {
		log.Printf("[Broker] Error en escritura al Coordinator: %v", err)
		return nil, err
	}

	log.Printf("[Broker] Respuesta del Coordinator: %s", resp.Message)

	return &clientmrpb.MonotonicWriteResponse{
		Ok:      resp.Ok,
		Message: fmt.Sprintf("Escritura monótona desde Broker: %s", resp.Message),
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("[Broker] Error al escuchar en :50051: %v", err)
	}

	s := grpc.NewServer()
	broker := &BrokerServer{}

	// Registrar el servicio ClientMR
	clientmrpb.RegisterClientMRServer(s, broker)

	log.Println("✅ Broker escuchando en :50051 (servicio ClientMR activo)")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("[Broker] Error al iniciar el servidor gRPC: %v", err)
	}
}
