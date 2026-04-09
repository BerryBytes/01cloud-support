package controllers

import (
	"net/http"
	"os"

	"github.com/berrybytes/01cloud-support/http/api/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (server *Server) setJSON(path string, next func(http.ResponseWriter, *http.Request), method string) {
	server.Router.HandleFunc(path, middleware.SetMiddlewareJSON(next)).Methods(method, "OPTIONS")
}
func (server *Server) setAdmin(path string, next func(http.ResponseWriter, *http.Request), method string) {
	server.setJSON(path, middleware.SetAdminMiddlewareAuthentication(next), method)
}

func (server *Server) initializeRoutes() {
	//server.Router.Use(middleware.CORS)
	server.Router.PathPrefix("/ticket/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL(os.Getenv("TICKET_API")+"/ticket/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("#swagger-ui"),
	))

	server.Router.PathPrefix("/ticket/docs/").Handler(http.StripPrefix("/ticket/docs/", http.FileServer(http.Dir("./docs"))))

	server.setJSON("/ticket", server.CreateTicket, "POST")
	server.setJSON("/ticket", server.ListTicket, "GET")
	server.setAdmin("/ticket/admin", server.ListTicketAdmin, "GET")
	server.setJSON("/ticket/reply", server.CreateTicketReply, "POST")
	server.setAdmin("/ticket/dashboard", server.TicketDashboard, "GET")
	server.setJSON("/ticket/note", server.CreateTicketNote, "POST")
	server.setJSON("/ticket/group", server.ListTicketGroup, "GET")
	server.setAdmin("/ticket/assign", server.AssignTicket, "POST")
	server.setAdmin("/ticket/group/stats", server.TicketStats, "GET")
	server.setAdmin("/ticket/group", server.CreateTicketGroups, "POST")
	server.setAdmin("/ticket/issue", server.CreateIssueType, "POST")
	server.setJSON("/ticket/{id}", server.UpdateTicket, "PUT")
	server.setJSON("/ticket/user", server.GetAdmin, "GET")
	server.setAdmin("/ticket/{id}", server.DeleteTicket, "DELETE")
	server.setJSON("/ticket/details/{id}", server.TicketDetail, "GET")
}
