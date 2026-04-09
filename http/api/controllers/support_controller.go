package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/berrybytes/01cloud-support/internal/models"
	"github.com/berrybytes/01cloud-support/internal/notifications"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
	"github.com/berrybytes/01cloud-support/pkg/proto/notification"

	"github.com/berrybytes/01cloud-support/http/api/responses"

	"github.com/gorilla/mux"
	"github.com/gorilla/schema"
)

// CreateTicketGroups godoc
// @Summary Create Ticket Groups
// @Description This API Endpoint is mainly used to create support Groups and Every Ticket Must belongs to Ticket Group
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.CreateTicketGroupsResponse
// @Param ticketGroup body pb.CreateTicketGroupsRequest true "ticketGroup"
// @Router /ticket/group [post]
func (server *Server) CreateTicketGroups(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	mes := &pb.CreateTicketGroupsRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.CreateTicketGroups(context.Background(), &pb.CreateTicketGroupsRequest{
		Title:       mes.Title,
		Description: mes.Description,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// CreateTicket godoc
// @Summary Create Support Ticket
// @Description This API Endpoint is mainly used to create support Tickets
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.CreateTicketResponse
// @Param ticket body pb.CreateTicketRequest true "ticket"
// @Router /ticket [post]
func (server *Server) CreateTicket(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	mes := &pb.CreateTicketRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	organizationID, err := strconv.ParseInt(r.Header.Get("x-org-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	mes.Ticket.UserId = userID
	mes.Ticket.Organization = organizationID

	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.CreateTicket(context.Background(), &pb.CreateTicketRequest{Ticket: mes.Ticket, Files: mes.Files})
	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	notifyInfo := notification.BasicInfoNotification{
		OrganizationID: organizationID,
		User:           userID,
	}
	admins := os.Getenv("ADMIN_ID")
	notificationBody := fmt.Sprintf("Created Support Ticket %v", mes.Ticket.Title)
	if len(admins) != 0 {
		for _, admin := range strings.Split(admins, ",") {
			if len(admin) == 0 {
				continue
			}
			adminID, err := strconv.ParseInt(admin, 10, 64)
			if err != nil {
				responses.ERROR(w, http.StatusInternalServerError, err)
				return
			}
			notifyAdmin := notification.BasicInfoNotification{
				OrganizationID: organizationID,
				User:           adminID,
			}
			go notifications.Notify(server.NotificationClient, &notifyAdmin, "created", notificationBody, "info", userID, gr.Ticket.Id)
		}
	}
	go notifications.Notify(server.NotificationClient, &notifyInfo, "created", notificationBody, "info", userID, gr.Ticket.Id)

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr,
	})
}

// ListTicketAdmin godoc
// @Summary List All Ticket Opened By All the User [Admin Only Routes]
// @Description This API Endpoint is used to List all the tickets opened by the user
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Param  user_id query integer  false "user_id"
// @Param page query integer false "page"
// @Param limit query integer false "limit"
// @Param status query string false "status"
// @Param category query string false "category"
// @Param priority query string false "priority"
// @Param query query string false "query"
// @Param assignee_id query integer false "assignee_id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.ListTicketResponse
// @Router /ticket/admin [get]
func (server *Server) ListTicketAdmin(w http.ResponseWriter, r *http.Request) {
	var query models.ListTicketAdminQuery
	var decoder = schema.NewDecoder()
	err := decoder.Decode(&query, r.URL.Query())

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	if query.Page < 1 {
		query.Page = 1
	}

	if query.Limit == 0 {
		query.Limit = 100
	}

	query.Offset = query.Limit * (query.Page - 1)
	c := pb.NewTicketClient(server.TicketClient)
	gr, err := c.ListTicket(context.Background(), &pb.ListTicketRequest{
		UserId:     query.UserID,
		Limit:      query.Limit,
		Offset:     query.Offset,
		Status:     query.Status,
		Category:   query.Category,
		Priority:   query.Priority,
		Query:      query.Query,
		AssigneeID: query.AsigneedID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr.GetTickets(),
	})
}

// ListTicket godoc
// @Summary List All Ticket Opened By the User
// @Description This API Endpoint is used to List all the tickets opened by the user
// @Param x-user-id header integer true "x-user-id"
// @Param page query integer false "page"
// @Param limit query integer false "limit"
// @Param status query string false "status"
// @Param category query string false "category"
// @Param priority query string false "priority"
// @Param query query string false "query"
// @Param assignee_id query integer false "assignee_id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.ListTicketResponse
// @Router /ticket [get]
func (server *Server) ListTicket(w http.ResponseWriter, r *http.Request) {
	var query models.ListTicketAdminQuery
	var decoder = schema.NewDecoder()
	err := decoder.Decode(&query, r.URL.Query())

	user := r.Header.Get("x-user-id")
	userID, err := strconv.ParseInt(user, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	if query.Page < 1 {
		query.Page = 1
	}

	if query.Limit == 0 {
		query.Limit = 100
	}
	query.Offset = query.Limit * (query.Page - 1)
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.ListTicket(context.Background(), &pb.ListTicketRequest{
		UserId:   userID,
		Limit:    query.Limit,
		Offset:   query.Offset,
		Status:   query.Status,
		Category: query.Category,
		Priority: query.Priority,
		Query:    query.Query,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr.GetTickets(),
	})
}

// TicketDetail godoc
// @Summary Get Ticket Details
// @Description This API Endpoint is used to get individual Ticket in Details
// @Param x-user-id header integer true "x-user-id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Param  id path string true "id"
// @Success 200 {object} pb.TicketDetailResponse
// @Router /ticket/details/{id} [get]
func (server *Server) TicketDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := strconv.ParseInt(vars["id"], 10, 64)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	user := r.Header.Get("x-user-id")
	userID, err := strconv.ParseInt(user, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	role := r.Header.Get("x-user-role")

	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.TicketDetail(context.Background(), &pb.TicketDetailRequest{
		Id:       id,
		UserRole: role,
		UserId:   userID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr,
	})
}

// CreateTicketReply godoc
// @Summary Reply for the Ticket Conversation
// @Description This API Endpoint is used to create Reply for Ticket Conversation
// @Param x-user-id header integer true "x-user-id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.CreateTicketReplyResponse
// @Param ticket body pb.CreateTicketReplyRequest true "ticket"
// @Router /ticket/reply [post]
func (server *Server) CreateTicketReply(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	id := r.Header.Get("x-user-id")
	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	mes := &pb.CreateTicketReplyRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.CreateTicketReply(context.Background(), &pb.CreateTicketReplyRequest{
		TicketId: mes.TicketId,
		Reply:    mes.Reply,
		UserId:   userID,
		File:     mes.File,
	})

	notifyInfo := notification.BasicInfoNotification{
		User: userID,
	}
	go notifications.Notify(server.NotificationClient, &notifyInfo, "replied", fmt.Sprintf("Replied to ticket #%d", mes.TicketId), "info", userID, mes.TicketId)

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// TicketDashboard godoc
// @Summary Get Ticket Dashboard
// @Description Stats of opened ticket and other details for Dashboard
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.TicketDashBoardResponse
// @Router /ticket/dashboard [get]
func (server *Server) TicketDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("x-user-id")

	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.TicketDashBoard(context.Background(), &pb.TicketDashBoardRequest{
		UserId: userID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr.GetStats(),
	})
}

// CreateTicketNote godoc
// @Summary Reply for the Ticket Conversation
// @Description This API Endpoint is used to create Reply for Ticket Conversation
// @Param x-user-id header integer true "x-user-id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.CreateTicketReplyResponse
// @Param ticket body pb.CreateTicketReplyRequest true "ticket"
// @Router /ticket/reply [post]
func (server *Server) CreateTicketNote(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	mes := &pb.CreateTicketNoteRequest{}
	id := r.Header.Get("x-user-id")

	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.CreateTicketNote(context.Background(), &pb.CreateTicketNoteRequest{
		TicketId: mes.TicketId,
		UserId:   userID,
		Note:     mes.Note,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// UpdateTicket godoc
// @Summary Update Ticket Access Restricted to ADMIN
// @Description Update Ticket Details Access Restricted to ADMIN Only
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.UpdateTicketResponse
// @Param  id path string true "id"
// @Param ticket body ticket.TicketRequest true "ticket"
// @Router /ticket/{id} [put]
func (server *Server) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	role := r.Header.Get("x-user-role")
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	mes := &pb.TicketRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.UpdateTicket(context.Background(), &pb.UpdateTicketRequest{
		Ticket: mes,
		Id:     id,
		Role:   role,
		UserId: userID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// DeleteTicket godoc
// @Summary Delete Ticket Access Restricted to ADMIN
// @Description Delete Ticket Details Access Restricted to ADMIN Only
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Param  id path string true "id"
// @Success 200 {object} pb.DeleteTicketResponse
// @Router /ticket/{id} [delete]
func (server *Server) DeleteTicket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := strconv.ParseInt(vars["id"], 10, 64)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.DeleteTicket(context.Background(), &pb.DeleteTicketRequest{
		Id: id,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// AssignTicket godoc
// @Summary Assign Ticket to People
// @Description This API Endpoint is used to assign ticket to respective Users or representative
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.AssignTicketResponse
// @Param ticket body pb.AssignTicketRequest true "ticket"
// @Router /ticket/assign [post]
func (server *Server) AssignTicket(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	mes := &pb.AssignTicketRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	id := r.Header.Get("x-user-id")

	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.AssignTicket(context.Background(), &pb.AssignTicketRequest{
		TicketId:   mes.TicketId,
		AssignedTo: mes.AssignedTo,
		AssignedBy: userID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}
	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}

// TicketStats godoc
// @Summary Get Ticket Groups
// @Description List all the ticket Groups
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.TicketDashBoardResponse
// @Router /ticket/group/stats [get]
func (server *Server) TicketStats(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("x-user-id")

	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.TicketGroups(context.Background(), &pb.TicketGroupsRequest{
		UserId: userID,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr,
	})
}

// GetAdmin godoc
// @Summary Get All Admin Users
// @Description Filters all users with Role Admin
// @Param x-user-id header integer true "x-user-id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.GetAdminUserResponse
// @Router /ticket/user [get]
func (server *Server) GetAdmin(w http.ResponseWriter, r *http.Request) {
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.GetAdmin(context.Background(), &pb.GetAdminUserRequest{})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr,
	})
}

// ListTicketGroup godoc
// @Summary Get Ticket Groups
// @Description List all the ticket Groups
// @Param x-user-id header integer true "x-user-id"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.ListTicketGroupResponse
// @Router /ticket/group [get]
func (server *Server) ListTicketGroup(w http.ResponseWriter, r *http.Request) {
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.ListTicketGroup(context.Background(), &pb.ListTicketGroupRequest{})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusOK, map[string]interface{}{
		"success": gr.GetOk(),
		"data":    gr.GetGroups(),
	})
}

// CreateIssueType godoc
// @Summary Create Issue Type
// @Description Issue Type Belongs to Ticket Groups and Each ticket belongs to some issue type
// @Param x-user-id header integer true "x-user-id"
// @Param x-user-role header string true "x-user-role"
// @Tags tickets
// @Accept  json
// @Produce  json
// @Success 200 {object} pb.CreateIssueTypeResponse
// @Param ticket body pb.CreateIssueTypeRequest true "ticket"
// @Router /ticket/issue [post]
func (server *Server) CreateIssueType(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	mes := &pb.CreateIssueTypeRequest{}

	err = json.Unmarshal(body, mes)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	c := pb.NewTicketClient(server.TicketClient)

	gr, err := c.CreateIssueType(context.Background(), &pb.CreateIssueTypeRequest{
		Title:       mes.Title,
		Description: mes.Description,
		SupportType: mes.SupportType,
	})

	if err != nil {
		responses.ERROR(w, http.StatusServiceUnavailable, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": gr.GetOk(),
	})
}
