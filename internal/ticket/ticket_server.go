package ticket

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/berrybytes/01cloud-support/internal/mailer"
	"github.com/berrybytes/01cloud-support/internal/models"
	"github.com/berrybytes/01cloud-support/internal/notifications"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
	"github.com/berrybytes/01cloud-support/pkg/proto/notification"
	"github.com/berrybytes/01cloud-support/utils"
	"github.com/jinzhu/gorm"
	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedTicketServer
	client       ClientInterface
	DB           *gorm.DB
	Mock         sqlmock.Sqlmock
	Notification *grpc.ClientConn
}

func New() *Server {
	s := &Server{}
	s.DB = models.Init()
	notificationClient, err := utils.GRPCConnection(os.Getenv("GRPC_NOTIFICATION_SERVER"))
	if err != nil {
		log.Fatal("Cannot connect to support client:", err)
	}
	s.Notification = notificationClient
	return s
}

type ClientInterface interface {
	Create(ticket *models.Ticket) (*models.Ticket, error)
}

func (s *Server) CreateTicket(ctx context.Context, request *pb.CreateTicketRequest) (*pb.CreateTicketResponse, error) {
	ticket := &models.Ticket{}
	ticket.FromGrpc(request.Ticket)

	ticketMeta := &models.TicketMeta{}
	ticket.Prepare()
	err := ticket.Validate()
	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	support := &models.SupportType{}

	_, err = support.Find(s.DB, ticket.SupportTypeID)

	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	issue := &models.IssueType{}

	_, err = issue.Find(s.DB, uint(ticket.IssueTypeID))

	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	savedTicket, err := ticket.Save(s.DB)

	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	for _, file := range request.Files {
		ticketMeta.FromGrpc(file)
		ticketMeta.TicketID = uint64(savedTicket.ID)
		ticketMeta.ID = 0
		_, err = ticketMeta.Save(s.DB)
		if err != nil {
			return &pb.CreateTicketResponse{Ok: false}, err
		}
	}

	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}
	user := models.User{}
	userget, err := user.Find(s.DB, uint(request.Ticket.UserId))
	if err == nil {
		email := mailer.GetMailForUser(userget.Email, savedTicket.ID)
		go notifications.NotifyEmail(s.Notification, &email)
	}
	emails := strings.Split(os.Getenv("SUPPORT_EMAILS"), ",")
	if len(emails) > 0 {
		email := mailer.GetMailForMultipleUser(emails, savedTicket.ID)
		go notifications.NotifyEmail(s.Notification, &email)
	}
	return &pb.CreateTicketResponse{Ok: true,
			Ticket: &pb.TicketMessage{
				Id:    int64(savedTicket.ID),
				Title: savedTicket.Title,
				Date:  uint64(savedTicket.CreatedAt.Unix()),
			}},
		nil
}

func (s *Server) GetAdmin(ctx context.Context, request *pb.GetAdminUserRequest) (*pb.GetAdminUserResponse, error) {
	user := models.User{}
	users, err := user.FindAdmin(s.DB)
	var adminUsers []*pb.User
	if err != nil {
		return &pb.GetAdminUserResponse{Ok: false, User: nil}, err
	}

	for userIndex := range users {
		userInfo := users[userIndex]
		adminUsers = append(adminUsers, &pb.User{
			Id:        int64(userInfo.ID),
			FirstName: userInfo.FirstName,
			LastName:  userInfo.LastName,
			Email:     userInfo.Email,
			Image:     userInfo.Image,
		})
	}
	return &pb.GetAdminUserResponse{Ok: true, User: adminUsers}, nil
}

func (s *Server) ListTicket(ctx context.Context, request *pb.ListTicketRequest) (*pb.ListTicketResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	var user *pb.User
	var ticketMessages []*pb.TicketMessage
	query := models.ListTicketAdminQuery{
		UserID:     request.UserId,
		Limit:      request.Limit,
		Status:     request.Status,
		Category:   request.Category,
		Priority:   request.Priority,
		Query:      request.Query,
		AsigneedID: request.AssigneeID,
		Offset:     request.Offset,
	}
	tickets, err := ticket.FindAll(s.DB, &query)
	if err != nil {
		return &pb.ListTicketResponse{Ok: false, Tickets: nil}, err
	}

	for info := range tickets {
		ticketInfo := tickets[info]
		if ticketInfo.User != nil {
			user = &pb.User{
				Id:        int64(ticketInfo.User.ID),
				FirstName: ticketInfo.User.FirstName,
				LastName:  ticketInfo.User.LastName,
				Email:     ticketInfo.User.Email,
				Image:     ticketInfo.User.Image,
			}
		}
		latestMsg, _ := ticketComment.FindLatestCommentOfTicket(s.DB, ticketInfo.ID)
		isTimeZero := latestMsg.CreatedAt == time.Time{}
		ticketMessages = append(ticketMessages, &pb.TicketMessage{
			Id:             int64(ticketInfo.ID),
			Title:          ticketInfo.Title,
			Category:       ticketInfo.SupportType.Title,
			Priority:       ticketInfo.Priority,
			Status:         ticketInfo.Status,
			Date:           uint64(ticketInfo.CreatedAt.Unix()),
			LastResponse:   uint64(latestMsg.CreatedAt.Unix()),
			IsLastResponse: isTimeZero,
			User:           user,
			Assignee:       ticketInfo.AssignedToUserID,
		})
	}

	return &pb.ListTicketResponse{Ok: true, Tickets: ticketMessages}, nil
}

func (s *Server) ListTicketGroup(ctx context.Context, request *pb.ListTicketGroupRequest) (*pb.ListTicketGroupResponse, error) {
	ticketGroup := &models.SupportType{}
	issueType := &models.IssueType{}

	issueTypes, err := issueType.FindAll(s.DB)
	if err != nil {
		return &pb.ListTicketGroupResponse{Groups: nil, Ok: false}, err
	}
	issueMap := make(map[int64][]*pb.Issues)

	for issueIndex := range issueTypes {
		issues := issueTypes[issueIndex]
		issueMap[issues.SupportTypeID] = append(issueMap[issues.SupportTypeID], &pb.Issues{
			Id:          int64(issues.ID),
			Title:       issues.Title,
			Description: issues.Description,
		})
	}

	ticketGroups, err := ticketGroup.FindAll(s.DB)
	if err != nil {
		return &pb.ListTicketGroupResponse{Groups: nil, Ok: false}, err
	}

	var ticketGroupsArray []*pb.TicketGroup

	for info := range ticketGroups {
		groups := ticketGroups[info]
		ticketGroupsArray = append(ticketGroupsArray, &pb.TicketGroup{
			Id:          int64(groups.ID),
			Title:       groups.Title,
			Description: groups.Description,
			Issues:      issueMap[int64(groups.ID)],
		})
	}

	if err != nil {
		return &pb.ListTicketGroupResponse{Ok: false, Groups: nil}, err
	}
	return &pb.ListTicketGroupResponse{Ok: true, Groups: ticketGroupsArray}, nil
}

func (s *Server) TicketDetail(ctx context.Context,
	request *pb.TicketDetailRequest) (*pb.TicketDetailResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	ticketCommentMeta := &models.TicketCommentMeta{}
	ticketMeta := &models.TicketMeta{}
	var user *pb.User

	var ticketComments []*pb.TicketConversation
	var ticketFiles []*pb.Attachment

	if request.Id == 0 {
		return &pb.TicketDetailResponse{Ok: false}, errors.New("ticket Id is required")
	}

	ticketInfo, err := ticket.Find(s.DB, uint(request.Id))
	if err != nil {
		return &pb.TicketDetailResponse{Ok: false}, err
	}

	if request.UserRole != utils.ADMIN && request.UserId != ticketInfo.UserID {
		return &pb.TicketDetailResponse{Ok: false}, errors.New("not authorized to access this resources")
	}

	if ticketInfo.User != nil {
		user = &pb.User{
			Id:        int64(ticketInfo.User.ID),
			FirstName: ticketInfo.User.FirstName,
			LastName:  ticketInfo.User.LastName,
			Email:     ticketInfo.User.Email,
			Image:     ticketInfo.User.Image,
		}
	}

	comments, err := ticketComment.FindByTicketID(s.DB, uint(request.Id))

	if err != nil {
		return &pb.TicketDetailResponse{Ok: false}, err
	}
	metaMap := make(map[int64][]*pb.Attachment)

	for commentIndex := range comments {
		comment := comments[commentIndex]
		commentMetas, _ := ticketCommentMeta.FindByTicketCommentID(s.DB, comment.ID)
		if len(commentMetas) != 0 {
			for commentMetaIndex := range commentMetas {
				commentMeta := commentMetas[commentMetaIndex]
				metaMap[int64(commentMeta.TicketCommentID)] = append(metaMap[int64(commentMeta.TicketCommentID)], &pb.Attachment{
					FileType:  commentMeta.AttributeType,
					FileValue: commentMeta.AttributeValue,
					FileName:  commentMeta.AttributeName,
				})
			}
		}
		var userName, userAvatar string
		if comment.User != nil {
			userName = fmt.Sprintf("%v %v", comment.User.FirstName, comment.User.LastName)
			userAvatar = comment.User.Image
		}
		ticketComments = append(ticketComments, &pb.TicketConversation{
			Id:         int64(comment.ID),
			UserId:     int64(comment.UserID),
			Message:    comment.Comment,
			Action:     comment.Action,
			Date:       uint64(comment.CreatedAt.Unix()),
			Files:      metaMap[int64(comment.ID)],
			UserName:   userName,
			UserAvatar: userAvatar,
		})
	}

	metas, _ := ticketMeta.FindByTicketID(s.DB, uint(request.Id))
	if metas != nil {
		for _, meta := range *metas {
			ticketFiles = append(ticketFiles, &pb.Attachment{
				FileType:  meta.AttributeType,
				FileValue: meta.AttributeValue,
				FileName:  meta.AttributeName,
			})
		}
	}
	latestMsg, _ := ticketComment.FindLatestCommentOfTicket(s.DB, ticketInfo.ID)
	var application *pb.Application
	var environment *pb.Environment
	var organization *pb.Organization
	var project *pb.Project

	if ticketInfo.Application != nil {
		application = &pb.Application{
			Id:   int64(ticketInfo.Application.ID),
			Name: ticketInfo.Application.Name,
		}
	} else {
		application = nil
	}

	if ticketInfo.Organization != nil {
		organization = &pb.Organization{
			Id:   int64(ticketInfo.Organization.ID),
			Name: ticketInfo.Organization.Name,
		}
	} else {
		organization = nil
	}

	if ticketInfo.Environment != nil {
		environment = &pb.Environment{
			Id:   int64(ticketInfo.Environment.ID),
			Name: ticketInfo.Environment.Name,
		}
	} else {
		environment = nil
	}

	if ticketInfo.Project != nil {
		project = &pb.Project{
			Id:   int64(ticketInfo.Project.ID),
			Name: ticketInfo.Project.Name,
		}
	} else {
		project = nil
	}

	isTimeZero := latestMsg.CreatedAt == time.Time{}
	res, err := &pb.TicketDetailResponse{TicketDetails: &pb.TicketMessage{
		Id:             int64(ticketInfo.ID),
		Title:          ticketInfo.Title,
		Category:       ticketInfo.SupportType.Title,
		Priority:       ticketInfo.Priority,
		Status:         ticketInfo.Status,
		Date:           uint64(ticketInfo.CreatedAt.Unix()),
		LastResponse:   uint64(latestMsg.CreatedAt.Unix()),
		IsLastResponse: isTimeZero,
		Application:    application,
		Environment:    environment,
		Organization:   organization,
		Project:        project,
		Assignee:       ticketInfo.AssignedToUserID,
		Notes:          ticketInfo.Notes,
		Description:    ticketInfo.Description,
		User:           user,
	},
		Files:        ticketFiles,
		Conversation: ticketComments,
		Ok:           true,
	}, nil
	if err != nil {
		return &pb.TicketDetailResponse{Ok: false}, err
	}
	return res, nil
}

func (s *Server) CreateTicketReply(ctx context.Context, request *pb.CreateTicketReplyRequest) (*pb.CreateTicketReplyResponse, error) {
	comment := &models.TicketComment{}
	user := &models.User{}
	commentMeta := &models.TicketCommentMeta{}
	comment.FromGrpc(request)
	comment.Prepare()
	err := comment.Validate()

	if err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}

	ticket := &models.Ticket{}

	ticketInfo, err := ticket.Find(s.DB, comment.TicketID)

	if err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}

	commentUser, err := user.Find(s.DB, comment.UserID)
	if err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}

	ticketComment, err := comment.Save(s.DB)

	if err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}

	for _, file := range request.File {
		commentMeta.FromGrpc(file)
		commentMeta.TicketCommentID = ticketComment.ID
		commentMeta.ID = 0
		_, err = commentMeta.Save(s.DB)
		if err != nil {
			return &pb.CreateTicketReplyResponse{Ok: false}, err
		}
	}

	participants, err := ticketComment.FindByTicketID(s.DB, ticketInfo.ID)
	if err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}
	unique := make(map[string]bool)
	for ticketIndex := range participants {
		ticket := participants[ticketIndex]
		if ticket.User != nil && ticket.User.ID != comment.UserID {
			if !unique[ticket.User.Email] {
				email := mailer.GetMailForConversation(ticket.User.Email, ticket.Ticket.ID, ticket.Ticket.Title, commentUser.FirstName)
				go notifications.NotifyEmail(s.Notification, &email)
				unique[ticket.User.Email] = true
			}
		}
	}
	userEmail := mailer.GetMailForConversation(ticketInfo.User.Email, ticketInfo.ID, ticketInfo.Title, ticketInfo.User.FirstName)
	go notifications.NotifyEmail(s.Notification, &userEmail)

	return &pb.CreateTicketReplyResponse{Ok: true}, nil
}

func (s *Server) TicketDashBoard(ctx context.Context, request *pb.TicketDashBoardRequest) (*pb.TicketDashBoardResponse, error) {
	ticket := models.Ticket{}

	var ticketStat []*pb.DashBoardStats

	stats, err := ticket.TicketDashBoard(s.DB)
	if stats != nil {
		for _, stat := range *stats {
			ticketStat = append(ticketStat, &pb.DashBoardStats{
				TicketType:  stat.Status,
				Count:       int32(stat.Count),
				TotalTicket: int32(stat.TotalIssue),
			})
		}
	}

	if err != nil {
		return &pb.TicketDashBoardResponse{Ok: false, Stats: nil}, err
	}
	return &pb.TicketDashBoardResponse{Stats: ticketStat}, nil
}

func (s *Server) CreateTicketNote(ctx context.Context, request *pb.CreateTicketNoteRequest) (*pb.CreateTicketNoteResponse, error) {
	ticket := &models.Ticket{}

	ticketInfo, err := ticket.Find(s.DB, uint(request.TicketId))

	if err != nil {
		return &pb.CreateTicketNoteResponse{Ok: false}, err
	}

	if ticketInfo.UserID != request.UserId {
		return &pb.CreateTicketNoteResponse{Ok: false}, errors.New("this ticket doesn't belongs to User")
	}
	ticket.Notes = request.Note
	ticket.ID = uint(request.TicketId)
	_, err = ticket.Update(s.DB, ticket.ID)
	if err != nil {
		return &pb.CreateTicketNoteResponse{Ok: false}, err
	}
	return &pb.CreateTicketNoteResponse{Ok: true}, nil
}

func (s *Server) AssignTicket(ctx context.Context, request *pb.AssignTicketRequest) (*pb.AssignTicketResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	user := &models.User{}
	if request.AssignedTo == 0 {
		return &pb.AssignTicketResponse{Ok: false}, errors.New("assigned To Must be valid")
	}
	_, err := ticket.Find(s.DB, uint(request.TicketId))

	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}

	ticket.ID = uint(request.TicketId)
	ticket.AssignedToUserID = request.AssignedTo

	_, err = ticket.Update(s.DB, ticket.ID)

	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	ticketComment.TicketID = ticket.ID
	ticketComment.UserID = uint(request.AssignedBy)
	ticketComment.Action = "assigned"
	assignee, err := user.Find(s.DB, uint(request.AssignedTo))
	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	ticketComment.Comment = fmt.Sprintf("Assigned to %v %v", assignee.FirstName, assignee.LastName)
	email := mailer.GetMailForAssignee(assignee.Email, ticket.ID)
	go notifications.NotifyEmail(s.Notification, &email)
	ownerEmail := mailer.GetMailForOwner(ticket.User.Email, ticket.ID, ticket.Title, assignee.FirstName)
	go notifications.NotifyEmail(s.Notification, &ownerEmail)
	_, err = ticketComment.Save(s.DB)
	notifyInfo := notification.BasicInfoNotification{
		User: ticket.UserID,
	}
	notificationBody := fmt.Sprintf("Assigned ticket #%d to %v %v ", ticket.ID, assignee.FirstName, assignee.LastName)
	go notifications.Notify(s.Notification, &notifyInfo, "assigned", notificationBody, "info", request.AssignedBy, request.TicketId)
	if err != nil {
		return &pb.AssignTicketResponse{Ok: true}, err
	}
	return &pb.AssignTicketResponse{Ok: true}, nil
}

func (s *Server) UpdateTicket(ctx context.Context, request *pb.UpdateTicketRequest) (*pb.UpdateTicketResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	ticket.FromGrpc(request.Ticket)
	t := &models.Ticket{}

	ticketInfo, err := t.Find(s.DB, uint(request.Id))

	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}

	if request.Role != utils.ADMIN && request.UserId != ticketInfo.UserID {
		return &pb.UpdateTicketResponse{Ok: false}, errors.New("not authorized to access this resources")
	}
	ticketComment.TicketID = uint(request.Id)
	if ticket.Status != "" && strings.EqualFold(ticket.Status, "open") {
		_, err = ticketComment.SaveLogs(s.DB, "re-opened", ticket.Notes, uint(request.UserId))
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	if ticket.Status != "" && strings.EqualFold(ticket.Status, "closed") {
		_, err = ticketComment.SaveLogs(s.DB, "closed", ticket.Notes, uint(request.UserId))
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	var message string

	if ticket.Title != "" && ticket.Title != ticketInfo.Title {
		message = fmt.Sprintf("Changed Title from %v to %v", ticketInfo.Title, ticket.Title)
		_, err = ticketComment.SaveLogs(s.DB, "updated", message, uint(request.UserId))
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	if ticket.Description != "" && ticket.Description != ticketInfo.Description {
		message = fmt.Sprintf("Changed Description from %v to %v", ticketInfo.Description, ticket.Description)
		_, err = ticketComment.SaveLogs(s.DB, "updated", message, uint(request.UserId))
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	if ticket.Priority != "" && ticket.Priority != ticketInfo.Priority {
		message = fmt.Sprintf("Changed Priority from %v to %v", ticketInfo.Priority, ticket.Priority)
		_, err = ticketComment.SaveLogs(s.DB, "updated", message, uint(request.UserId))
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	_, err = ticket.Update(s.DB, uint(request.Id))
	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}
	ticketInfo.Prepare()
	return &pb.UpdateTicketResponse{Ok: true}, nil
}

func (s *Server) DeleteTicket(ctx context.Context, request *pb.DeleteTicketRequest) (*pb.DeleteTicketResponse, error) {
	ticket := &models.Ticket{}

	err := ticket.Delete(s.DB, uint(request.Id))
	if err != nil {
		return &pb.DeleteTicketResponse{Ok: false}, err
	}
	return &pb.DeleteTicketResponse{Ok: true}, nil
}

func (s *Server) TicketGroups(ctx context.Context, request *pb.TicketGroupsRequest) (*pb.TicketGroupsResponse, error) {
	group := &models.SupportType{}

	var ticketGroups []*pb.TicketGroupStat

	supportTypes, err := group.FindSupportTypeAndIssueCount(s.DB)

	if supportTypes != nil {
		for _, support := range *supportTypes {
			ticketGroups = append(ticketGroups, &pb.TicketGroupStat{
				Date:          uint64(support.CreatedAt.Unix()),
				ServiceType:   support.Title,
				IssueCount:    int32(support.Issues),
				AssigneeCount: int32(support.Assignees),
				Status:        true,
			})
		}
	}

	if err != nil {
		return &pb.TicketGroupsResponse{Groups: nil}, nil
	}
	return &pb.TicketGroupsResponse{Groups: ticketGroups}, nil
}

func (s *Server) CreateTicketGroups(ctx context.Context, request *pb.CreateTicketGroupsRequest) (*pb.CreateTicketGroupsResponse, error) {
	ticketGroups := &models.SupportType{}
	ticketGroups.FromGrpc(request)

	ticketGroups.Prepare()
	err := ticketGroups.Validate()

	if err != nil {
		return &pb.CreateTicketGroupsResponse{Ok: false}, err
	}

	_, err = ticketGroups.Save(s.DB)

	if err != nil {
		return &pb.CreateTicketGroupsResponse{Ok: false}, err
	}
	return &pb.CreateTicketGroupsResponse{Ok: true}, nil
}

func (s *Server) CreateIssueType(ctx context.Context, request *pb.CreateIssueTypeRequest) (*pb.CreateIssueTypeResponse, error) {
	issueType := models.IssueType{}
	supportType := models.SupportType{}

	issueType.FromGrpc(request)

	issueType.Prepare()

	err := issueType.Validate()
	if err != nil {
		return &pb.CreateIssueTypeResponse{Ok: false}, err
	}

	_, err = supportType.Find(s.DB, issueType.SupportTypeID)

	if err != nil {
		return &pb.CreateIssueTypeResponse{Ok: false}, err
	}

	_, err = supportType.Find(s.DB, issueType.SupportTypeID)
	if err != nil {
		return &pb.CreateIssueTypeResponse{Ok: false}, err
	}

	_, err = issueType.Save(s.DB)

	if err != nil {
		return &pb.CreateIssueTypeResponse{Ok: false}, err
	}
	return &pb.CreateIssueTypeResponse{Ok: true}, nil
}
