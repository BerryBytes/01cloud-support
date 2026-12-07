package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"

	"github.com/berrybytes/01cloud-support/internal/convert"
	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type TicketComment struct {
	gorm.Model
	UserID   uint    `gorm:"not null" json:"user_id"`
	User     *User   `gorm:"foreignkey:UserID" json:"user"`
	Ticket   *Ticket `gorm:"foreignkey:TicketID" json:"ticket"`
	TicketID uint    `gorm:"not null" json:"ticket_id"`
	Comment  string  `gorm:"not null" json:"comment"`
	Action   string  `gorm:"not null;default:'reply'" json:"action"`
}

func (data *TicketComment) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

// FromGrpc fills the comment from a reply request. It returns an
// InvalidArgument error for negative IDs; zero IDs are rejected by Validate.
func (data *TicketComment) FromGrpc(protoMessage *pb.CreateTicketReplyRequest) error {
	ticketID, err := convert.NonNegativeID(protoMessage.TicketId)
	if err != nil {
		return err
	}
	userID, err := convert.NonNegativeID(protoMessage.UserId)
	if err != nil {
		return err
	}
	data.TicketID = ticketID
	data.Comment = protoMessage.Reply
	data.UserID = userID
	return nil
}

func (data *TicketComment) Validate() error {
	if data.Comment == "" {
		return errors.New("comment is required")
	}

	if data.TicketID == 0 {
		return errors.New("ticket ID is required")
	}

	if data.UserID == 0 {
		return errors.New("user ID is required")
	}
	return nil
}

func (data *TicketComment) SaveLogs(db *gorm.DB, action, comment string, userID uint) (*TicketComment, error) {
	data.Action = action
	data.Comment = comment
	data.UserID = userID
	data.ID = 0
	err := db.Debug().Model(&TicketComment{}).Create(&data).Error
	if err != nil {
		return &TicketComment{}, err
	}
	return data, nil
}

func (data *TicketComment) Save(db *gorm.DB) (*TicketComment, error) {
	err := db.Debug().Model(&TicketComment{}).Create(&data).Error
	if err != nil {
		return &TicketComment{}, err
	}
	return data, nil
}

func (data *TicketComment) Find(db *gorm.DB, id uint) (*TicketComment, error) {
	err := db.Debug().Model(&TicketComment{}).Where("id=?", id).Take(data).Error

	if err != nil {
		return &TicketComment{}, err
	}

	return data, nil
}

func (data *TicketComment) FindByTicketID(db *gorm.DB, id uint) ([]TicketComment, error) {
	datas := []TicketComment{}
	err := db.Debug().Model(&TicketComment{}).Preload("Ticket").Preload("User").
		Where("ticket_id=?", id).Find(&datas).Error

	if err != nil {
		return []TicketComment{}, err
	}

	return datas, nil
}

func (data *TicketComment) FindLatestCommentOfTicket(db *gorm.DB, id uint) (*TicketComment, error) {
	err := db.Debug().Model(&TicketComment{}).Where("id=?", id).Take(data).Error
	if err != nil {
		return &TicketComment{}, err
	}

	return data, nil
}

func (data *TicketComment) FindAll(db *gorm.DB) (*[]TicketComment, error) {
	datas := []TicketComment{}
	err := db.Debug().Model(&TicketComment{}).Order("id desc").Find(&datas).Error

	if err != nil {
		return &[]TicketComment{}, err
	}
	return &datas, nil
}

func (data *TicketComment) Update(db *gorm.DB) (*TicketComment, error) {
	err := db.Debug().Model(&TicketComment{}).Where("id=?", data.ID).Updates(data).Error
	if err != nil {
		return &TicketComment{}, err
	}
	return data, nil
}
