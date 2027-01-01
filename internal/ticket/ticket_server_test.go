package ticket

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"gopkg.in/go-playground/assert.v1"

	"github.com/berrybytes/01cloud-support/internal/models"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

// Shared test values.
const (
	bufTarget              = "passthrough:///bufnet"
	colID                  = "id"
	errTitleRequired       = "title is required"
	errRecordNotFound      = "record not found"
	errSupportTypeNotFound = "Support Type ID not found"
	priorityHigh           = "High"
	issueTitle             = "Deployment Pipeline Not working"
	issueDescription       = "This issue originated due to..."
)

func TestMain(m *testing.M) {
	// The .env file is optional: these tests use a mocked database.
	err := godotenv.Load("../../.env")
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Error getting env %v\n", err)
	}

	os.Exit(m.Run())
}

func NewTestClient() *TestClient {
	var db *sql.DB
	client := &TestClient{}
	db, mock, err := sqlmock.New()
	client.Mock = mock
	if err != nil {
		log.Fatal("Unable to create New Mock:", err)
	}
	client.DB, err = gorm.Open("postgres", db)
	if err != nil {
		fmt.Printf("Cannot connect to %s database\n", "postgres")
		log.Fatal("This is the error:", err)
	}
	return client
}

func dialer(vc *TestClient) func(context.Context, string) (net.Conn, error) {
	listener := bufconn.Listen(1024 * 1024)

	server := grpc.NewServer()

	pb.RegisterTicketServer(server, &Server{client: vc, Mock: vc.Mock, DB: vc.DB})

	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()

	return func(context.Context, string) (net.Conn, error) {
		return listener.Dial()
	}
}

type TestClient struct {
	DB   *gorm.DB
	Mock sqlmock.Sqlmock
}

func (t *TestClient) Create(_ *models.Ticket) (*models.Ticket, error) {
	return nil, nil
}

func TestServer_CreateTicketGroups(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		userID  int64
		res     *pb.CreateTicketGroupsResponse
		errCode codes.Code
		errMsg  string
	}{
		{
			"Ticket Group without Title",
			"",
			415,
			&pb.CreateTicketGroupsResponse{Ok: false},
			codes.Internal,
			errTitleRequired,
		},
	}
	ctx := context.Background()
	var server = NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			server.Mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "support_types"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID})).WillReturnError(nil)
			request := &pb.CreateTicketGroupsRequest{Title: tt.title}
			response, err := client.CreateTicketGroups(ctx, request)
			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_CreateIssueType(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		supportType int64
		res         *pb.CreateIssueTypeResponse
		errCode     codes.Code
		errMsg      string
	}{
		{
			"Error Issue",
			"",
			1,
			&pb.CreateIssueTypeResponse{Ok: false},
			codes.Internal,
			errTitleRequired,
		},
		{
			"Bad Issue",
			"Sano Issue",
			2255555,
			&pb.CreateIssueTypeResponse{Ok: false},
			codes.Internal,
			errRecordNotFound,
		},
	}
	ctx := context.Background()
	var server = NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			server.Mock.MatchExpectationsInOrder(false)
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "support_types"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			server.Mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "issue_types"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			request := &pb.CreateIssueTypeRequest{Title: tt.title, SupportType: tt.supportType}
			response, err := client.CreateIssueType(ctx, request)

			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk(), "received", response.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_CreateTicket(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		supportType int64
		userID      int64
		priority    string
		issueType   int64
		project     int64
		application int64
		environment int64
		description string
		res         *pb.CreateTicketResponse
		errCode     codes.Code
		errMsg      string
	}{
		{
			"Empty Title Issue",
			"",
			748,
			512,
			priorityHigh,
			145,
			752,
			354,
			2,
			issueDescription,
			&pb.CreateTicketResponse{Ok: false},
			codes.Internal,
			errTitleRequired,
		},
		{
			"Ticket Without UserId",
			"Docker Container Issue",
			748,
			0,
			"Medium",
			145,
			752,
			354,
			2,
			issueDescription,
			&pb.CreateTicketResponse{Ok: false},
			codes.Internal,
			"user ID is required",
		},
		{
			errSupportTypeNotFound,
			issueTitle,
			741,
			360,
			priorityHigh,
			149,
			754,
			353,
			1,
			issueDescription,
			nil,
			codes.Internal,
			errRecordNotFound,
		},
		{
			errSupportTypeNotFound,
			issueTitle,
			741,
			360,
			"",
			149,
			754,
			353,
			1,
			issueDescription,
			&pb.CreateTicketResponse{Ok: false},
			codes.Internal,
			"priority is required",
		},
	}
	ctx := context.Background()
	var server = NewTestClient()

	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.CreateTicketRequest{
				Ticket: &pb.TicketRequest{
					Title:       tt.title,
					UserId:      tt.userID,
					SupportType: tt.supportType,
					Priority:    tt.priority,
					IssueType:   tt.issueType,
					Project:     tt.project,
					Application: tt.application,
					Environment: tt.environment,
					Description: tt.description,
				},
			}
			server.Mock.MatchExpectationsInOrder(false)
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "support_types"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "issue_types"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "support_types"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			server.Mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))
			response, err := client.CreateTicket(ctx, request)

			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_AssignTicket(t *testing.T) {
	tests := []struct {
		name       string
		ticketID   int64
		assignedTo int64
		res        *pb.AssignTicketResponse
		errCode    codes.Code
		errMsg     string
	}{
		{
			"TicketId Doesn't Exists",
			47456,
			1475,
			&pb.AssignTicketResponse{Ok: false},
			codes.NotFound,
			errRecordNotFound,
		},
		{
			"UserId doesn't exists",
			1,
			0,
			&pb.AssignTicketResponse{Ok: false},
			codes.NotFound,
			"assigned To Must be valid",
		},
	}

	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			server.Mock.MatchExpectationsInOrder(false)
			request := &pb.AssignTicketRequest{TicketId: tt.ticketID, AssignedTo: tt.assignedTo, AssignedBy: 1}
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tickets"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`UPDATE "tickets"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))
			response, err := client.AssignTicket(ctx, request)

			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk(), "received", response.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_CreateTicketNote(t *testing.T) {
	tests := []struct {
		name     string
		ticketID int64
		userID   int64
		note     string
		res      *pb.CreateTicketNoteResponse
		errCode  codes.Code
		errMsg   string
	}{
		{
			"Ticket Doesn't Exists",
			1478,
			894,
			"Note for the ticket",
			&pb.CreateTicketNoteResponse{Ok: false},
			codes.Internal,
			errRecordNotFound,
		},
	}

	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			request := &pb.CreateTicketNoteRequest{TicketId: tt.ticketID, UserId: tt.userID, Note: tt.note}
			server.Mock.MatchExpectationsInOrder(false)
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tickets"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "support_types"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "issue_types"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))
			server.Mock.ExpectQuery(regexp.QuoteMeta(`UPDATE "tickets"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))
			response, err := client.CreateTicketNote(ctx, request)

			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk(), "received", response.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_CreateTicketReply(t *testing.T) {
	tests := []struct {
		name     string
		ticketID int64
		userID   int64
		reply    string
		res      *pb.CreateTicketReplyResponse
		errCode  codes.Code
		errMsg   string
	}{
		{
			"Empty Comment",
			1,
			4789,
			"",
			&pb.CreateTicketReplyResponse{Ok: false},
			codes.Internal,
			"comment is required",
		},
		{
			"Without TicketID",
			0,
			4789,
			"Some Comment",
			&pb.CreateTicketReplyResponse{Ok: false},
			codes.Internal,
			"ticket ID is required",
		},
	}
	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	client := pb.NewTicketClient(conn)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			server.Mock.MatchExpectationsInOrder(false)
			request := &pb.CreateTicketReplyRequest{TicketId: tt.ticketID, Reply: tt.reply, UserId: tt.userID}
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tickets"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}).AddRow(1))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "support_types"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}).AddRow(1))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "issue_types"`)).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}).AddRow(1))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "ticket_comments"`)).WillReturnRows(sqlmock.NewRows(
				[]string{colID}))

			response, err := client.CreateTicketReply(ctx, request)
			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk(), "received", response.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_ListTicket(t *testing.T) {
	ctx := context.Background()
	var server = NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}
	server.Mock.MatchExpectationsInOrder(false)
	server.Mock.ExpectBegin()
	defer conn.Close()
	client := pb.NewTicketClient(conn)
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tickets"`)).
		WillReturnRows(sqlmock.NewRows(
			[]string{colID}))
	data, err := client.ListTicket(ctx, &pb.ListTicketRequest{UserId: 1475})
	if err != nil {
		t.Error("error not expected", err.Error())
	}
	if data != nil {
		assert.Equal(t, len(data.Tickets), 0)
	} else {
		t.Error("data should not be blank")
	}
}

func TestServer_GetAdmin(t *testing.T) {
	ctx := context.Background()
	var server = NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}
	server.Mock.MatchExpectationsInOrder(false)
	server.Mock.ExpectBegin()
	defer conn.Close()
	client := pb.NewTicketClient(conn)
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows(
			[]string{colID}))
	data, err := client.GetAdmin(ctx, &pb.GetAdminUserRequest{})
	if err != nil {
		t.Error("error not expected", err.Error())
	}
	if data != nil {
		assert.Equal(t, len(data.User), 0)
	} else {
		t.Error("data should not be blank")
	}
}

// func TestServer_DeleteTicket(t *testing.T) {
// 	ctx := context.Background()
// 	var server = NewTestClient()
// 	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()
// 	server.Mock.ExpectBegin()
// 	client := pb.NewTicketClient(conn)
// 	server.Mock.ExpectQuery(regexp.QuoteMeta(`UPDATE "tickets"`)).
// 		WillReturnRows(sqlmock.NewRows(
// 			[]string{colID}))
// 	data, err := client.DeleteTicket(ctx, &pb.DeleteTicketRequest{})
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	if data != nil {
// 		assert.Equal(t, data.Ok, false)
// 	} else {
// 		t.Error("data should not be blank")
// 	}
// }

func TestServer_TicketDashBoard(t *testing.T) {
	ctx := context.Background()
	var server = NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewTicketClient(conn)
	server.Mock.ExpectQuery(regexp.QuoteMeta(`select status,
	count(status),
	(select count(*) from issue_types it) totalIssue
	from tickets
	group by status`)).WillReturnRows(sqlmock.NewRows(
		[]string{colID}))
	data, err := client.TicketDashBoard(ctx, &pb.TicketDashBoardRequest{UserId: 146})
	if err != nil {
		t.Error("error not expected", err.Error())
	}
	if data != nil {
		assert.Equal(t, len(data.Stats), 0)
	} else {
		t.Error("data should not be blank")
	}
}

func TestServer_TicketDetail(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		res     *pb.TicketDetailResponse
		errCode codes.Code
		errMsg  string
	}{
		{
			"Ticket ID doesn't exists",
			4789,
			&pb.TicketDetailResponse{Ok: false},
			codes.OK,
			errRecordNotFound,
		},
		{
			"Zero Ticket ID",
			0,
			&pb.TicketDetailResponse{Ok: false},
			codes.Internal,
			"ticket Id is required",
		},
	}
	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewTicketClient(conn)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			server.Mock.MatchExpectationsInOrder(false)
			request := &pb.TicketDetailRequest{Id: tt.id}
			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "ticket_comments"`)).
				WithArgs(tt.id).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tickets"`)).
				WithArgs(tt.id).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))

			server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "ticket_meta"`)).
				WithArgs(tt.id).
				WillReturnRows(sqlmock.NewRows(
					[]string{colID}))
			response, err := client.TicketDetail(ctx, request)

			if response != nil {
				if response.GetOk() != tt.res.GetOk() {
					t.Error("response: expected", tt.res.GetOk())
				}
			}

			if err != nil {
				if er, ok := status.FromError(err); ok {
					if er.Message() != tt.errMsg {
						t.Error("error message: expected", tt.errMsg, "received", er.Message())
					}
				}
			}
		})
	}
}

func TestServer_TicketGroups(t *testing.T) {
	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`select title,
	created_at,
	(select count(*) from issue_types
	where support_type_id = st.id) issues,
	(select count(distinct(t.assigned_to)) from tickets t
	where t.support_type_id = st.id) assignees
	from support_types st`)).
		WillReturnRows(sqlmock.NewRows(
			[]string{colID}))
	client := pb.NewTicketClient(conn)

	data, err := client.TicketGroups(ctx, &pb.TicketGroupsRequest{UserId: 14})
	if err != nil {
		t.Error("error not expected", err.Error())
	}
	if data != nil {
		assert.Equal(t, len(data.Groups), 0)
	} else {
		t.Error("data should not be blank")
	}
}

// Invalid IDs must be rejected before any database call: with gorm v1 a zero
// primary key can turn an update into an insert or a delete into a table-wide one.
func TestServer_RejectsInvalidIDs(t *testing.T) {
	ctx := context.Background()
	server := NewTestClient()
	conn, err := grpc.NewClient(bufTarget, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(dialer(server)))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewTicketClient(conn)

	calls := map[string]func() error{
		"DeleteTicket negative id": func() error {
			_, err := client.DeleteTicket(ctx, &pb.DeleteTicketRequest{Id: -1})
			return err
		},
		"DeleteTicket zero id": func() error {
			_, err := client.DeleteTicket(ctx, &pb.DeleteTicketRequest{Id: 0})
			return err
		},
		"UpdateTicket negative id": func() error {
			_, err := client.UpdateTicket(ctx, &pb.UpdateTicketRequest{Id: -5, UserId: 1, Ticket: &pb.TicketRequest{}})
			return err
		},
		"UpdateTicket negative user id": func() error {
			_, err := client.UpdateTicket(ctx, &pb.UpdateTicketRequest{Id: 5, UserId: -1, Ticket: &pb.TicketRequest{}})
			return err
		},
		"AssignTicket negative ticket id": func() error {
			_, err := client.AssignTicket(ctx, &pb.AssignTicketRequest{TicketId: -1, AssignedTo: 2, AssignedBy: 3})
			return err
		},
		"AssignTicket missing assigned by": func() error {
			_, err := client.AssignTicket(ctx, &pb.AssignTicketRequest{TicketId: 1, AssignedTo: 2})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if code := status.Code(call()); code != codes.InvalidArgument {
				t.Errorf("want InvalidArgument, got %v", code)
			}
		})
	}
	if err := server.Mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
