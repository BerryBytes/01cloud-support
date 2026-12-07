package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	ticket "github.com/berrybytes/01cloud-support/internal/ticket"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error getting env, mot coming through %v", err)
	}

	address := os.Getenv("GRPC_SERVER_PORT")
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", fmt.Sprintf(":%v", address))

	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	s := ticket.New()
	pb.RegisterTicketServer(server, s)
	reflection.Register(server)
	log.Info("Running server in address :", address)
	log.Fatal(server.Serve(listener))
}
