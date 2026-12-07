package models

import (
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/jinzhu/gorm"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type Ticket struct {
	gorm.Model
	Title            string        `gorm:"not null; size:255" json:"title"`
	Priority         string        `gorm:"not null;" json:"priority"`
	ProjectID        int64         `gorm:"null;" json:"project_id"`
	ApplicationID    int64         `gorm:"null;" json:"application_id"`
	EnvironmentID    int64         `gorm:"null;" json:"environment_id"`
	OrganizationID   int64         `gorm:"null;" json:"organization_id"`
	Organization     *Organization `gorm:"foreignkey:OrganizationID" json:"organization"`
	Description      string        `gorm:"not null" json:"description"`
	Application      *Application  `gorm:"foreignkey:ApplicationID" json:"application"`
	Project          *Project      `gorm:"foreignkey:ProjectID" json:"project"`
	Environment      *Environment  `gorm:"foreignkey:EnvironmentID" json:"environment"`
	SupportType      *SupportType  `gorm:"foreignkey:SupportTypeID" json:"support_type"`
	SupportTypeID    int64         `gorm:"not null" json:"support_type_id"`
	IssueType        *IssueType    `gorm:"foreignkey:IssueTypeID" json:"issue_type"`
	IssueTypeID      int64         `gorm:"null" json:"issue_type_id"`
	User             *User         `gorm:"foreignkey:UserID" json:"user"`
	UserID           int64         `gorm:"not null" json:"user_id"`
	AssignedToUserID int64         `gorm:"null" json:"assigned_to_user_id"`
	Notes            string        `gorm:"null" json:"notes"`
	Status           string        `gorm:"not null" json:"status"`
}

func (data *Ticket) FromGrpc(protoMessage *pb.TicketRequest) {
	data.Title = protoMessage.Title
	data.Priority = protoMessage.Priority
	data.ProjectID = protoMessage.Project
	data.ApplicationID = protoMessage.Application
	data.EnvironmentID = protoMessage.Environment
	data.Description = protoMessage.Description
	data.SupportTypeID = protoMessage.SupportType
	data.IssueTypeID = protoMessage.IssueType
	data.UserID = protoMessage.UserId
	data.AssignedToUserID = protoMessage.AssignedTo
	data.Notes = protoMessage.Note
	data.Status = protoMessage.Status
	data.OrganizationID = protoMessage.Organization
}

type TicketDashboardStats struct {
	Status     string `json:"status"`
	Count      int64  `json:"count"`
	TotalIssue int64  `json:"totalIssue"`
}

type ListTicketAdminQuery struct {
	UserID     int64  `schema:"user_id"`
	Page       int64  `schema:"page"`
	Limit      int64  `schema:"limit"`
	Status     string `schema:"status"`
	Category   int64  `schema:"category"`
	Priority   string `schema:"priority"`
	Query      string `schema:"query"`
	AsigneedID int64  `schema:"assignee_id"`
	Offset     int64
}

func (data *Ticket) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
	data.Status = "Open"
}

func (data *Ticket) Validate() error {
	if data.Title == "" {
		return errors.New("title is required")
	}

	if data.Priority == "" {
		return errors.New("priority is required")
	}

	if data.UserID == 0 {
		return errors.New("user ID is required")
	}

	if data.SupportTypeID == 0 {
		return errors.New("support Type ID is required")
	}
	return nil
}

func (data *Ticket) Save(db *gorm.DB) (*Ticket, error) {
	err := db.Debug().Model(&Ticket{}).Create(&data).Error
	if err != nil {
		return &Ticket{}, err
	}
	return data, nil
}

func (data *Ticket) Find(db *gorm.DB, id uint) (*Ticket, error) {
	err := db.Debug().Model(&Ticket{}).
		Preload("SupportType").
		Preload("IssueType").
		Preload("Application").
		Preload("Environment").
		Preload("Project").
		Preload("Organization").
		Preload("User").
		Where("id=?", id).
		Take(data).Error

	if err != nil {
		return &Ticket{}, err
	}

	return data, nil
}

func (data *Ticket) TicketDashBoard(db *gorm.DB) (*[]TicketDashboardStats, error) {
	var stats []TicketDashboardStats

	rows, err := db.Debug().Raw(`select status,
	count(status),
	(select count(*) from issue_types it) totalIssue
	from tickets
	group by status`).Rows()

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var stat TicketDashboardStats
		err = db.ScanRows(rows, &stat)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		stats = append(stats, stat)
	}

	if rows.Err() != nil {
		return nil, err
	}
	return &stats, nil
}

// Ticket columns that FindAll can filter on.
const (
	colUserID           = "user_id"
	colAssignedToUserID = "assigned_to_user_id"
	colSupportTypeID    = "support_type_id"
)

func (data *Ticket) FindAll(db *gorm.DB, query *ListTicketAdminQuery) ([]Ticket, error) {
	datas := []Ticket{}
	queryMap := map[string]interface{}{
		colUserID:           query.UserID,
		colAssignedToUserID: query.AsigneedID,
		colSupportTypeID:    query.Category,
	}
	m := make(map[string]interface{})
	for i, val := range queryMap {
		switch i {
		case colUserID, colAssignedToUserID, colSupportTypeID:
			if !reflect.ValueOf(val).IsZero() {
				m[i] = val
			}
		}
	}

	a := db.Debug().Model(&Ticket{}).
		Preload("SupportType").
		Preload("IssueType").
		Preload("User")
	a = a.Where(m)
	if query.Query != "" {
		a = a.Where("lower(title) like ? or lower(description) like ? or CAST(id as TEXT) like ?",
			"%"+strings.ToLower(query.Query)+"%",
			"%"+strings.ToLower(query.Query)+"%",
			"%"+query.Query+"%",
		)
	}

	if query.Priority != "" {
		a = a.Where("lower(priority)=?", strings.ToLower(query.Priority))
	}

	if query.Status != "" {
		a = a.Where("lower(status)=?", strings.ToLower(query.Status))
	}
	a = a.Order("id desc").
		Limit(query.Limit).
		Offset(query.Offset)

	err := a.Find(&datas).Error

	if err != nil {
		return []Ticket{}, err
	}
	return datas, nil
}

func (data *Ticket) Update(db *gorm.DB, id uint) (*Ticket, error) {
	var ticket = Ticket{}
	if data.Title != "" {
		ticket.Title = data.Title
	}
	if data.Description != "" {
		ticket.Description = data.Description
	}
	if data.Priority != "" {
		ticket.Priority = data.Priority
	}
	if data.ApplicationID != 0 {
		ticket.ApplicationID = data.ApplicationID
	}
	if data.EnvironmentID != 0 {
		ticket.EnvironmentID = data.EnvironmentID
	}
	if data.IssueTypeID != 0 {
		ticket.IssueTypeID = data.IssueTypeID
	}
	if data.SupportTypeID != 0 {
		ticket.SupportTypeID = data.SupportTypeID
	}
	if data.AssignedToUserID != 0 {
		ticket.AssignedToUserID = data.AssignedToUserID
	}
	if data.Notes != "" {
		ticket.Notes = data.Notes
	}
	if data.Status != "" {
		ticket.Status = data.Status
	}
	if data.UserID != 0 {
		ticket.UserID = data.UserID
	}

	err := db.Debug().Model(&Ticket{}).Where("id=?", id).Updates(ticket).Error
	if err != nil {
		return &Ticket{}, err
	}
	return data, nil
}

func (data *Ticket) Delete(db *gorm.DB, id uint) error {
	err := db.Debug().Model(&Ticket{}).Delete(&Ticket{}, "id=?", id).Error
	if err != nil {
		return err
	}
	return nil
}
