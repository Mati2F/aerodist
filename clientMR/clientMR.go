package main

import (
	"context"
	"fmt"
	"log"
	"time"

	clientmrpb "aerodist/clientMR/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

func main() {
	// Conectarse al Broker
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("[ClientMR] Error al conectar con Broker: %v", err)
	}
	defer conn.Close()

	client := clientmrpb.NewClientMRClient(conn)

	clientID := "cliMR1"
	flightID := "IB-6833"
	requestID := "req-001"
	seat := "21A"

	// --- Escritura Monótona ---
	log.Printf("[ClientMR] Enviando solicitud de escritura monótona (vuelo=%s, asiento=%s)...", flightID, seat)
	writeResp, err := client.DoMonotonicWrite(context.Background(), &clientmrpb.MonotonicWriteRequest{
		ClientId:  clientID,
		RequestId: requestID,
		FlightId:  flightID,
		Seat:      seat,
	})
	if err != nil {
		log.Fatalf("[ClientMR] Error en escritura: %v", err)
	}
	log.Printf("[ClientMR] Respuesta: %s", writeResp.Message)

	// Esperar un momento para simular propagación
	time.Sleep(1 * time.Second)

	// --- Lectura Monótona ---
	log.Printf("[ClientMR] Solicitando lectura monótona (vuelo=%s)...", flightID)
	readResp, err := client.DoMonotonicRead(context.Background(), &clientmrpb.MonotonicReadRequest{
		ClientId: clientID,
		FlightId: flightID,
	})
	if err != nil {
		log.Fatalf("[ClientMR] Error en lectura: %v", err)
	}

	if readResp.Ok {
		log.Printf("[ClientMR] Lectura monótona exitosa: asiento %s (%s)", readResp.Seat, readResp.Message)
	} else {
		log.Printf("[ClientMR] Lectura fallida: %s", readResp.Message)
	}

	fmt.Println("✅ Flujo MR completado correctamente.")
}
