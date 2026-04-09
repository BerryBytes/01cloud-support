package controllers

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/berrybytes/01cloud-support/utils"

	"github.com/gorilla/mux"
	"google.golang.org/grpc"
)

type Server struct {
	Router             *mux.Router
	TicketClient       *grpc.ClientConn
	NotificationClient *grpc.ClientConn
}

func (server *Server) Initialize() {
	supportClient, err := utils.GRPCConnection(os.Getenv("GRPC_SUPPORT_SERVER"))
	if err != nil {
		log.Fatal("Cannot connect to support client:", err)
	}

	notificationClient, err := utils.GRPCConnection(os.Getenv("GRPC_NOTIFICATION_SERVER"))
	if err != nil {
		log.Fatal("Cannot connect to support client:", err)
	}

	server.Router = mux.NewRouter()
	server.TicketClient = supportClient
	server.NotificationClient = notificationClient

	server.initializeRoutes()
}

func (server *Server) Run(addr string) {
	server.Initialize()
	fmt.Println("Server is running on PORT :5000")
	log.Fatal(http.ListenAndServe(addr, server.Router))
}
