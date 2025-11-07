package main

import (
	"context"
	"log"
	"time"

	coordpb "aerodist/coordinator/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("127.0.0.1:50052", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Error conectando al Coordinator: %v", err)
	}
	defer conn.Close()
	client := coordpb.NewCoordinatorClient(conn)

	// Paso 1: Check-in
	log.Println("[ClientRYW] Realizando Check-in (vuelo IB-6833, asiento 21A)")
	resp, err := client.DoCheckIn(context.Background(), &coordpb.CheckInRequest{
		ClientId: "P1",
		FlightId: "IB-6833",
		Seat:     "21A",
	})
	if err != nil || !resp.Ok {
		log.Fatalf("[ClientRYW] Error en Check-in: %v", err)
	}
	log.Printf("[ClientRYW] %s", resp.Message)

	time.Sleep(1 * time.Second)

	// Paso 2: GetBoardingPass
	log.Println("[ClientRYW] Solicitando tarjeta de embarque...")
	pass, err := client.GetBoardingPass(context.Background(), &coordpb.BoardingPassRequest{
		ClientId: "P1",
		FlightId: "IB-6833",
	})
	if err != nil {
		log.Fatalf("[ClientRYW] Error en lectura: %v", err)
	}

	log.Printf("[ClientRYW] Tarjeta de embarque => asiento %s (%s)", pass.Seat, pass.Message)
}
