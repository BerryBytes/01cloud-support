package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type TicketMeta struct {
	gorm.Model
	AttributeName  string `gorm:"null" json:"attributeName"`
	AttributeValue string `gorm:"null" json:"attributeValue"`
	AttributeType  string `gorm:"null" json:"attributeType"`
	TicketID       uint64 `gorm:"not null" json:"ticketId"`
}

func (data *TicketMeta) FromGrpc(protoMessage *pb.Attachment) {
	data.AttributeName = protoMessage.FileName
	data.AttributeType = protoMessage.FileType
	data.AttributeValue = protoMessage.FileValue
}

func (data *TicketMeta) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

func (data *TicketMeta) Validate() error {
	if data.TicketID == 0 {
		return errors.New("ticketId is required")
	}

	if data.AttributeValue == "" {
		return errors.New("attrubute Value is required")
	}
	return nil
}

func (data *TicketMeta) Save(db *gorm.DB) (*TicketMeta, error) {
	err := db.Debug().Model(&TicketMeta{}).Create(&data).Error
	if err != nil {
		return &TicketMeta{}, err
	}
	return data, nil
}

func (data *TicketMeta) Find(db *gorm.DB, id uint) (*TicketMeta, error) {
	err := db.Debug().Model(&TicketMeta{}).Where("id=?", id).Take(data).Error

	if err != nil {
		return &TicketMeta{}, err
	}

	return data, nil
}

func (data *TicketMeta) FindByTicketID(db *gorm.DB, id uint) (*[]TicketMeta, error) {
	datas := []TicketMeta{}
	err := db.Debug().Model(&TicketMeta{}).Where("ticket_id=?", id).Order("id desc").Find(&datas).Error

	if err != nil {
		return &[]TicketMeta{}, err
	}
	return &datas, nil
}

func (data *TicketMeta) FindAll(db *gorm.DB) (*[]TicketMeta, error) {
	datas := []TicketMeta{}
	err := db.Debug().Model(&TicketMeta{}).Order("id desc").Find(&datas).Error

	if err != nil {
		return &[]TicketMeta{}, err
	}
	return &datas, nil
}

func (data *TicketMeta) Update(db *gorm.DB) (*TicketMeta, error) {
	err := db.Debug().Model(&TicketMeta{}).Where("id=?", data.ID).Updates(data).Error
	if err != nil {
		return &TicketMeta{}, err
	}
	return data, nil
}
