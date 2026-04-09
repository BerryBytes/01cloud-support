package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"
)

type TicketLogs struct {
	gorm.Model
	TicketID    int64   `gorm:"not null" json:"ticket_id"`
	Ticket      *Ticket `gorm:"foreignkey:TicketID" json:"ticket"`
	TriggeredBy int64   `gorm:"not null" json:"triggered_by"`
	User        *User   `gorm:"foreignkey:TriggeredBy" json:"user"`
	Action      string  `gorm:"not null" json:"action"`
	AssigneeTo  int64   `gorm:"null" json:"assignee_to"`
	Assignee    *User   `gorm:"foreignkey:AssigneeTo" json:"assignee"`
	Extras      string  `gorm:"null" json:"extras"`
}

func (data *TicketLogs) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

func (data *TicketLogs) Validate() error {
	if data.Action == "" {
		return errors.New("action is required")
	}

	if data.TriggeredBy == 0 {
		return errors.New("triggered By is required")
	}
	return nil
}

func (data *TicketLogs) Save(db *gorm.DB) (*TicketLogs, error) {
	err := db.Debug().Model(&TicketLogs{}).Create(&data).Error
	if err != nil {
		return &TicketLogs{}, err
	}
	return data, nil
}

func (data *TicketLogs) Find(db *gorm.DB, id int64) ([]TicketLogs, error) {
	datas := []TicketLogs{}
	err := db.Debug().Model(&TicketLogs{}).Where("ticket_id=?", id).Find(&datas).Error
	if err != nil {
		return []TicketLogs{}, err
	}
	return datas, nil
}
