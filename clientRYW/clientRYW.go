package main

import (
	"context"
	"log"
	"time"

	clientpb "aerodist/clientRYW/proto/grpc-server/proto"

	"google.golang.org/grpc"
)

// =======================
// Cliente RYW (Check-in)
// =======================

func main() {
	conn, err := grpc.Dial("127.0.0.1:50052", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Error conectando al Coordinator: %v", err)
	}
	defer conn.Close()

	client := clientpb.NewClientRYWClient(conn)

	resp, err := client.DoCheckIn(context.Background(), &clientpb.CheckInRequest{
		ClientId: "cli1", FlightId: "IB-6833", Seat: "21A",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Check-in: %v", resp.Message)
	time.Sleep(1 * time.Second)
}
