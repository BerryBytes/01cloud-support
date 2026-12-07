package main

import (
	"context"
	"log"
	"time"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const MaxWaitTime = 5

func main() {
	// Set up a connection to the server.
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	c := pb.NewTicketClient(conn)
	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*MaxWaitTime)
	defer cancel()
	createTicket(ctx, c)
	listTicket(ctx, c)
	ticketDetail(ctx, c)
	createTicketReply(ctx, c)
	ticketDashBoard(ctx, c)
	createTicketNote(ctx, c)
	assignTicket(ctx, c)
	ticketGroup(ctx, c)
	createTicketGroup(ctx, c)
	createIssueType(ctx, c)
}

func createTicket(ctx context.Context, c pb.TicketClient) {
	r, err := c.CreateTicket(ctx, &pb.CreateTicketRequest{
		Ticket: &pb.TicketRequest{
			Title:       "Ramro Ticket",
			SupportType: 2,
			Priority:    "HIGH",
			IssueType:   2,
			Project:     15,
			Application: 25,
			Environment: 0,
			Description: "Test Description",
			UserId:      7457,
		},
		Files: nil,
	})
	if err != nil {
		log.Fatalf("could not create Ticket: %v", err)
	}
	log.Printf("Ticket Created: %v", r.Ok)
}

func listTicket(ctx context.Context, c pb.TicketClient) {
	r, err := c.ListTicket(ctx, &pb.ListTicketRequest{UserId: 7457})

	if err != nil {
		log.Fatalf("could not list Tickets: %v", err)
	}
	log.Printf("Listed Ticket: %v", r.Tickets)
}

func ticketDetail(ctx context.Context, c pb.TicketClient) {
	r, err := c.TicketDetail(ctx, &pb.TicketDetailRequest{Id: 15})

	if err != nil {
		log.Fatalf("could not retrieve Ticket Detail: %v", err)
	}
	log.Printf("Ticket Details: %v", r)
}

func createTicketReply(ctx context.Context, c pb.TicketClient) {
	r, err := c.CreateTicketReply(ctx, &pb.CreateTicketReplyRequest{
		TicketId: 15,
		Reply:    "Some Reply",
		UserId:   1457,
		File:     nil,
	})

	if err != nil {
		log.Fatalf("could not create Ticket Reply: %v", err)
	}
	log.Printf("Ticket Reply: %v", r.Ok)
}

func ticketDashBoard(ctx context.Context, c pb.TicketClient) {
	r, err := c.TicketDashBoard(ctx, &pb.TicketDashBoardRequest{UserId: 1475})

	if err != nil {
		log.Fatalf("could not get Ticket Dashboard: %v", err)
	}
	log.Printf("Ticket Dashboard: %v", r)
}

func createTicketNote(ctx context.Context, c pb.TicketClient) {
	r, err := c.CreateTicketNote(ctx, &pb.CreateTicketNoteRequest{
		TicketId: 14,
		UserId:   7896,
		Note:     "Sample Test",
	})

	if err != nil {
		log.Fatalf("could not get Create Ticket Note: %v", err)
	}
	log.Printf("Created Ticket Note: %v", r.Ok)
}

func assignTicket(ctx context.Context, c pb.TicketClient) {
	r, err := c.AssignTicket(ctx, &pb.AssignTicketRequest{
		TicketId:   14,
		AssignedTo: 14789,
		AssignedBy: 1,
	})

	if err != nil {
		log.Fatalf("could not Assign Ticket to User: %v", err)
	}
	log.Printf("Assigned ticket to user: %v", r.Ok)
}

func ticketGroup(ctx context.Context, c pb.TicketClient) {
	r, err := c.TicketGroups(ctx, &pb.TicketGroupsRequest{UserId: 1475})

	if err != nil {
		log.Fatalf("could not Get Ticket Groups: %v", err)
	}
	log.Printf("Ticket Groups: %v", r)
}

func createTicketGroup(ctx context.Context, c pb.TicketClient) {
	r, err := c.CreateTicketGroups(ctx, &pb.CreateTicketGroupsRequest{
		Title:       "Sales and Marketing",
		Description: "For all the sales and marketing related Queries",
	})

	if err != nil {
		log.Fatalf("could not Create Ticket Groups: %v", err)
	}
	log.Printf("Created Ticket Groups: %v", r.Ok)
}

func createIssueType(ctx context.Context, c pb.TicketClient) {
	r, err := c.CreateIssueType(ctx, &pb.CreateIssueTypeRequest{
		Title:       "Client Test Issue",
		SupportType: 3,
		Description: "Some Dummy Test Description",
	})
	if err != nil {
		log.Fatalf("could not Create Ticket Groups: %v", err)
	}
	log.Printf("Created Ticket Groups: %v", r.Ok)
}
