package ticket

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jinzhu/gorm"
	"google.golang.org/grpc"

	"github.com/berrybytes/01cloud-support/internal/convert"
	"github.com/berrybytes/01cloud-support/internal/mailer"
	"github.com/berrybytes/01cloud-support/internal/models"
	"github.com/berrybytes/01cloud-support/internal/notifications"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
	"github.com/berrybytes/01cloud-support/pkg/proto/notification"
	"github.com/berrybytes/01cloud-support/utils"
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

func (s *Server) CreateTicket(_ context.Context, request *pb.CreateTicketRequest) (*pb.CreateTicketResponse, error) {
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

	issueTypeID, err := convert.ID(ticket.IssueTypeID)
	if err != nil {
		return &pb.CreateTicketResponse{Ok: false}, err
	}

	issue := &models.IssueType{}

	_, err = issue.Find(s.DB, issueTypeID)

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
	if userID, idErr := convert.ID(request.Ticket.UserId); idErr == nil {
		if userget, findErr := user.Find(s.DB, userID); findErr == nil {
			email := mailer.GetMailForUser(userget.Email, savedTicket.ID)
			go notifications.NotifyEmail(s.Notification, &email)
		}
	}
	emails := strings.Split(os.Getenv("SUPPORT_EMAILS"), ",")
	if len(emails) > 0 {
		email := mailer.GetMailForMultipleUser(emails, savedTicket.ID)
		go notifications.NotifyEmail(s.Notification, &email)
	}
	return &pb.CreateTicketResponse{Ok: true,
			Ticket: &pb.TicketMessage{
				Id:    convert.ToInt64(savedTicket.ID),
				Title: savedTicket.Title,
				Date:  convert.UnixSeconds(savedTicket.CreatedAt),
			}},
		nil
}

func (s *Server) GetAdmin(_ context.Context, _ *pb.GetAdminUserRequest) (*pb.GetAdminUserResponse, error) {
	user := models.User{}
	users, err := user.FindAdmin(s.DB)
	var adminUsers []*pb.User
	if err != nil {
		return &pb.GetAdminUserResponse{Ok: false, User: nil}, err
	}

	for userIndex := range users {
		userInfo := users[userIndex]
		adminUsers = append(adminUsers, &pb.User{
			Id:        convert.ToInt64(userInfo.ID),
			FirstName: userInfo.FirstName,
			LastName:  userInfo.LastName,
			Email:     userInfo.Email,
			Image:     userInfo.Image,
		})
	}
	return &pb.GetAdminUserResponse{Ok: true, User: adminUsers}, nil
}

func (s *Server) ListTicket(_ context.Context, request *pb.ListTicketRequest) (*pb.ListTicketResponse, error) {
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
				Id:        convert.ToInt64(ticketInfo.User.ID),
				FirstName: ticketInfo.User.FirstName,
				LastName:  ticketInfo.User.LastName,
				Email:     ticketInfo.User.Email,
				Image:     ticketInfo.User.Image,
			}
		}
		latestMsg, _ := ticketComment.FindLatestCommentOfTicket(s.DB, ticketInfo.ID)
		isTimeZero := latestMsg.CreatedAt.IsZero()
		ticketMessages = append(ticketMessages, &pb.TicketMessage{
			Id:             convert.ToInt64(ticketInfo.ID),
			Title:          ticketInfo.Title,
			Category:       ticketInfo.SupportType.Title,
			Priority:       ticketInfo.Priority,
			Status:         ticketInfo.Status,
			Date:           convert.UnixSeconds(ticketInfo.CreatedAt),
			LastResponse:   convert.UnixSeconds(latestMsg.CreatedAt),
			IsLastResponse: isTimeZero,
			User:           user,
			Assignee:       ticketInfo.AssignedToUserID,
		})
	}

	return &pb.ListTicketResponse{Ok: true, Tickets: ticketMessages}, nil
}

func (s *Server) ListTicketGroup(_ context.Context, _ *pb.ListTicketGroupRequest) (*pb.ListTicketGroupResponse, error) {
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
			Id:          convert.ToInt64(issues.ID),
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
			Id:          convert.ToInt64(groups.ID),
			Title:       groups.Title,
			Description: groups.Description,
			Issues:      issueMap[convert.ToInt64(groups.ID)],
		})
	}

	if err != nil {
		return &pb.ListTicketGroupResponse{Ok: false, Groups: nil}, err
	}
	return &pb.ListTicketGroupResponse{Ok: true, Groups: ticketGroupsArray}, nil
}

func (s *Server) TicketDetail(_ context.Context,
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

	ticketID, err := convert.ID(request.Id)
	if err != nil {
		return &pb.TicketDetailResponse{Ok: false}, err
	}

	ticketInfo, err := ticket.Find(s.DB, ticketID)
	if err != nil {
		return &pb.TicketDetailResponse{Ok: false}, err
	}

	if request.UserRole != utils.ADMIN && request.UserId != ticketInfo.UserID {
		return &pb.TicketDetailResponse{Ok: false}, errors.New("not authorized to access this resources")
	}

	if ticketInfo.User != nil {
		user = &pb.User{
			Id:        convert.ToInt64(ticketInfo.User.ID),
			FirstName: ticketInfo.User.FirstName,
			LastName:  ticketInfo.User.LastName,
			Email:     ticketInfo.User.Email,
			Image:     ticketInfo.User.Image,
		}
	}

	comments, err := ticketComment.FindByTicketID(s.DB, ticketID)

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
				metaMap[convert.ToInt64(commentMeta.TicketCommentID)] = append(metaMap[convert.ToInt64(commentMeta.TicketCommentID)], &pb.Attachment{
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
			Id:         convert.ToInt64(comment.ID),
			UserId:     convert.ToInt64(comment.UserID),
			Message:    comment.Comment,
			Action:     comment.Action,
			Date:       convert.UnixSeconds(comment.CreatedAt),
			Files:      metaMap[convert.ToInt64(comment.ID)],
			UserName:   userName,
			UserAvatar: userAvatar,
		})
	}

	metas, _ := ticketMeta.FindByTicketID(s.DB, ticketID)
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
			Id:   convert.ToInt64(ticketInfo.Application.ID),
			Name: ticketInfo.Application.Name,
		}
	}

	if ticketInfo.Organization != nil {
		organization = &pb.Organization{
			Id:   convert.ToInt64(ticketInfo.Organization.ID),
			Name: ticketInfo.Organization.Name,
		}
	}

	if ticketInfo.Environment != nil {
		environment = &pb.Environment{
			Id:   convert.ToInt64(ticketInfo.Environment.ID),
			Name: ticketInfo.Environment.Name,
		}
	}

	if ticketInfo.Project != nil {
		project = &pb.Project{
			Id:   convert.ToInt64(ticketInfo.Project.ID),
			Name: ticketInfo.Project.Name,
		}
	}

	isTimeZero := latestMsg.CreatedAt.IsZero()
	res, err := &pb.TicketDetailResponse{TicketDetails: &pb.TicketMessage{
		Id:             convert.ToInt64(ticketInfo.ID),
		Title:          ticketInfo.Title,
		Category:       ticketInfo.SupportType.Title,
		Priority:       ticketInfo.Priority,
		Status:         ticketInfo.Status,
		Date:           convert.UnixSeconds(ticketInfo.CreatedAt),
		LastResponse:   convert.UnixSeconds(latestMsg.CreatedAt),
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

func (s *Server) CreateTicketReply(_ context.Context, request *pb.CreateTicketReplyRequest) (*pb.CreateTicketReplyResponse, error) {
	comment := &models.TicketComment{}
	user := &models.User{}
	commentMeta := &models.TicketCommentMeta{}
	if err := comment.FromGrpc(request); err != nil {
		return &pb.CreateTicketReplyResponse{Ok: false}, err
	}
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

func (s *Server) TicketDashBoard(_ context.Context, _ *pb.TicketDashBoardRequest) (*pb.TicketDashBoardResponse, error) {
	ticket := models.Ticket{}

	var ticketStat []*pb.DashBoardStats

	stats, err := ticket.TicketDashBoard(s.DB)
	if stats != nil {
		for _, stat := range *stats {
			ticketStat = append(ticketStat, &pb.DashBoardStats{
				TicketType:  stat.Status,
				Count:       convert.ToInt32(stat.Count),
				TotalTicket: convert.ToInt32(stat.TotalIssue),
			})
		}
	}

	if err != nil {
		return &pb.TicketDashBoardResponse{Ok: false, Stats: nil}, err
	}
	return &pb.TicketDashBoardResponse{Stats: ticketStat}, nil
}

func (s *Server) CreateTicketNote(_ context.Context, request *pb.CreateTicketNoteRequest) (*pb.CreateTicketNoteResponse, error) {
	ticketID, err := convert.ID(request.TicketId)
	if err != nil {
		return &pb.CreateTicketNoteResponse{Ok: false}, err
	}

	ticket := &models.Ticket{}

	ticketInfo, err := ticket.Find(s.DB, ticketID)

	if err != nil {
		return &pb.CreateTicketNoteResponse{Ok: false}, err
	}

	if ticketInfo.UserID != request.UserId {
		return &pb.CreateTicketNoteResponse{Ok: false}, errors.New("this ticket doesn't belongs to User")
	}
	ticket.Notes = request.Note
	ticket.ID = ticketID
	_, err = ticket.Update(s.DB, ticket.ID)
	if err != nil {
		return &pb.CreateTicketNoteResponse{Ok: false}, err
	}
	return &pb.CreateTicketNoteResponse{Ok: true}, nil
}

func (s *Server) AssignTicket(_ context.Context, request *pb.AssignTicketRequest) (*pb.AssignTicketResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	user := &models.User{}
	if request.AssignedTo == 0 {
		return &pb.AssignTicketResponse{Ok: false}, errors.New("assigned To Must be valid")
	}
	ticketID, err := convert.ID(request.TicketId)
	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	assignedTo, err := convert.ID(request.AssignedTo)
	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	assignedBy, err := convert.ID(request.AssignedBy)
	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	_, err = ticket.Find(s.DB, ticketID)

	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}

	ticket.ID = ticketID
	ticket.AssignedToUserID = request.AssignedTo

	_, err = ticket.Update(s.DB, ticket.ID)

	if err != nil {
		return &pb.AssignTicketResponse{Ok: false}, err
	}
	ticketComment.TicketID = ticket.ID
	ticketComment.UserID = assignedBy
	ticketComment.Action = "assigned"
	assignee, err := user.Find(s.DB, assignedTo)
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

func (s *Server) UpdateTicket(_ context.Context, request *pb.UpdateTicketRequest) (*pb.UpdateTicketResponse, error) {
	ticket := &models.Ticket{}
	ticketComment := &models.TicketComment{}
	ticket.FromGrpc(request.Ticket)
	t := &models.Ticket{}

	ticketID, err := convert.ID(request.Id)
	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}
	userID, err := convert.ID(request.UserId)
	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}

	ticketInfo, err := t.Find(s.DB, ticketID)

	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}

	if request.Role != utils.ADMIN && request.UserId != ticketInfo.UserID {
		return &pb.UpdateTicketResponse{Ok: false}, errors.New("not authorized to access this resources")
	}
	ticketComment.TicketID = ticketID
	for _, entry := range ticketChangeLogs(ticketInfo, ticket) {
		_, err = ticketComment.SaveLogs(s.DB, entry.action, entry.message, userID)
		if err != nil {
			return &pb.UpdateTicketResponse{Ok: true}, err
		}
	}

	_, err = ticket.Update(s.DB, ticketID)
	if err != nil {
		return &pb.UpdateTicketResponse{Ok: false}, err
	}
	ticketInfo.Prepare()
	return &pb.UpdateTicketResponse{Ok: true}, nil
}

// changeLog is one audit entry recorded on a ticket when it is updated.
type changeLog struct {
	action  string
	message string
}

// ticketChangeLogs returns the audit entries for applying update to current,
// in the order they are recorded.
func ticketChangeLogs(current, update *models.Ticket) []changeLog {
	var logs []changeLog
	if update.Status != "" && strings.EqualFold(update.Status, "open") {
		logs = append(logs, changeLog{"re-opened", update.Notes})
	}
	if update.Status != "" && strings.EqualFold(update.Status, "closed") {
		logs = append(logs, changeLog{"closed", update.Notes})
	}
	fields := []struct{ name, from, to string }{
		{"Title", current.Title, update.Title},
		{"Description", current.Description, update.Description},
		{"Priority", current.Priority, update.Priority},
	}
	for _, f := range fields {
		if f.to != "" && f.to != f.from {
			logs = append(logs, changeLog{"updated", fmt.Sprintf("Changed %s from %v to %v", f.name, f.from, f.to)})
		}
	}
	return logs
}

func (s *Server) DeleteTicket(_ context.Context, request *pb.DeleteTicketRequest) (*pb.DeleteTicketResponse, error) {
	ticketID, err := convert.ID(request.Id)
	if err != nil {
		return &pb.DeleteTicketResponse{Ok: false}, err
	}

	ticket := &models.Ticket{}

	err = ticket.Delete(s.DB, ticketID)
	if err != nil {
		return &pb.DeleteTicketResponse{Ok: false}, err
	}
	return &pb.DeleteTicketResponse{Ok: true}, nil
}

func (s *Server) TicketGroups(_ context.Context, _ *pb.TicketGroupsRequest) (*pb.TicketGroupsResponse, error) {
	group := &models.SupportType{}

	var ticketGroups []*pb.TicketGroupStat

	supportTypes, err := group.FindSupportTypeAndIssueCount(s.DB)

	if supportTypes != nil {
		for _, support := range *supportTypes {
			ticketGroups = append(ticketGroups, &pb.TicketGroupStat{
				Date:          convert.UnixSeconds(support.CreatedAt),
				ServiceType:   support.Title,
				IssueCount:    convert.ToInt32(support.Issues),
				AssigneeCount: convert.ToInt32(support.Assignees),
				Status:        true,
			})
		}
	}

	if err != nil {
		return &pb.TicketGroupsResponse{Groups: nil}, nil
	}
	return &pb.TicketGroupsResponse{Groups: ticketGroups}, nil
}

func (s *Server) CreateTicketGroups(_ context.Context, request *pb.CreateTicketGroupsRequest) (*pb.CreateTicketGroupsResponse, error) {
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

func (s *Server) CreateIssueType(_ context.Context, request *pb.CreateIssueTypeRequest) (*pb.CreateIssueTypeResponse, error) {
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
