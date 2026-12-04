package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type TicketCommentMeta struct {
	gorm.Model
	AttributeName   string         `gorm:"null" json:"attribute_name"`
	AttributeValue  string         `gorm:"null" json:"attribute_value"`
	AttributeType   string         `gorm:"null" json:"attribute_type"`
	TicketComment   *TicketComment `gorm:"foreignkey:TicketCommentID" json:"ticket_comment"`
	TicketCommentID uint           `gorm:"not null" json:"ticket_comment_id"`
}

func (data *TicketCommentMeta) FromGrpc(protoMessage *pb.Attachment) {
	data.AttributeName = protoMessage.FileName
	data.AttributeType = protoMessage.FileType
	data.AttributeValue = protoMessage.FileValue
}

func (data *TicketCommentMeta) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

func (data *TicketCommentMeta) Validate() error {
	if data.TicketCommentID == 0 {
		return errors.New("ticket Comment ID is required")
	}

	if data.AttributeValue == "" {
		return errors.New("attribute Value is required")
	}
	return nil
}

func (data *TicketCommentMeta) Save(db *gorm.DB) (*TicketCommentMeta, error) {
	err := db.Debug().Model(&TicketCommentMeta{}).Create(&data).Error
	if err != nil {
		return &TicketCommentMeta{}, err
	}
	return data, nil
}

func (data *TicketCommentMeta) Find(db *gorm.DB, id uint) (*TicketCommentMeta, error) {
	err := db.Debug().Model(&TicketCommentMeta{}).Where("id=?", id).Take(data).Error

	if err != nil {
		return &TicketCommentMeta{}, err
	}
	return data, nil
}

func (data *TicketCommentMeta) FindByTicketCommentID(db *gorm.DB, id uint) ([]TicketCommentMeta, error) {
	datas := []TicketCommentMeta{}
	err := db.Debug().Model(&TicketCommentMeta{}).Where("ticket_comment_id=?", id).Find(&datas).Error

	if err != nil {
		return []TicketCommentMeta{}, err
	}

	return datas, nil
}

func (data *TicketCommentMeta) FindAll(db *gorm.DB) (*[]TicketCommentMeta, error) {
	datas := []TicketCommentMeta{}
	err := db.Debug().Model(&TicketCommentMeta{}).Order("id desc").Find(&datas).Error

	if err != nil {
		return &[]TicketCommentMeta{}, err
	}
	return &datas, nil
}

func (data *TicketCommentMeta) Update(db *gorm.DB) (*TicketCommentMeta, error) {
	err := db.Debug().Model(&TicketCommentMeta{}).Where("id=?", data.ID).Updates(data).Error
	if err != nil {
		return &TicketCommentMeta{}, err
	}
	return data, nil
}
