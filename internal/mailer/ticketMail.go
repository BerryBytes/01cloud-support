package mailer

import (
	"fmt"
	"os"

	"github.com/berrybytes/01cloud-support/pkg/proto/notification"
)

func SendEmailWithAction(email string, ticketID uint, subject, body string) notification.SendEmailMessage {
	return SendMultipleEmailWithAction([]string{email}, ticketID, subject, body)
}
func SendMultipleEmailWithAction(emails []string, ticketID uint, subject, body string) notification.SendEmailMessage {
	ticketLink := fmt.Sprintf("%v/ticket/%d", os.Getenv("HOST_URL"), ticketID)
	return notification.SendEmailMessage{
		Body:    body,
		Link:    ticketLink,
		User:    emails,
		Subject: subject,
		Caption: "Open Ticket",
	}
}
func SendEmail(email, body, subject string) notification.SendEmailMessage {
	return SendMultipleEmail([]string{email}, body, subject)
}
func SendMultipleEmail(emails []string, body, subject string) notification.SendEmailMessage {
	return notification.SendEmailMessage{
		Body:    body,
		User:    emails,
		Subject: subject,
	}
}

func GetMailForAssignee(toUser string, ticketID uint) notification.SendEmailMessage {
	subject := fmt.Sprintf("Ticket assigned  #%d", ticketID)
	body := fmt.Sprintf("You have been assigned for the ticket #%d", ticketID)
	return SendEmailWithAction(toUser, ticketID, subject, body)
}

func GetMailForOwner(toUser string, ticketID uint, ticketTitle, assignedUser string) notification.SendEmailMessage {
	subject := fmt.Sprintf("Ticket assigned #%d", ticketID)
	body := fmt.Sprintf("%v has been assigned to ticket #%d(%v)", assignedUser, ticketID, ticketTitle)
	return SendEmailWithAction(toUser, ticketID, subject, body)
}

func GetMailForConversation(toUser string, ticketID uint, ticketTitle, userName string) notification.SendEmailMessage {
	subject := fmt.Sprintf("Reply for ticket #%d", ticketID)
	body := fmt.Sprintf("You got reply on your ticket titled '%s'[Ticket ID: #%d]. Click to see the message.", ticketTitle, ticketID)
	return SendEmailWithAction(toUser, ticketID, subject, body)
}

func GetMailForUser(toUser string, ticketID uint) notification.SendEmailMessage {
	subject := fmt.Sprintf("Submitted message for ticket #%d", ticketID)
	body := fmt.Sprintf(`This is just a quick note to inform you that we received your
		message and have already started working on resolving your issue [Ticket ID: %d].
		If you have any further questions or concerns,please let us know.`, ticketID)
	return SendEmailWithAction(toUser, ticketID, subject, body)
}

func GetMailForMultipleUser(toUser []string, ticketID uint) notification.SendEmailMessage {
	subject := fmt.Sprintf("Submitted message for ticket #%d", ticketID)
	body := fmt.Sprintf(`This is just a quick note to inform you that we received your
		message and have already started working on resolving your issue [Ticket ID: %d].
		If you have any further questions or concerns,please let us know.`, ticketID)
	return SendMultipleEmailWithAction(toUser, ticketID, subject, body)
}
