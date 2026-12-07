package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type IssueType struct {
	gorm.Model
	Title         string       `gorm:"not null" json:"title"`
	Description   string       `gorm:"null" json:"description"`
	SupportType   *SupportType `gorm:"foreignkey:SupportTypeID" json:"support_type"`
	SupportTypeID int64        `gorm:"not null" json:"support_type_id"`
}

func (data *IssueType) FromGrpc(protoMessage *pb.CreateIssueTypeRequest) {
	data.Title = protoMessage.Title
	data.SupportTypeID = protoMessage.SupportType
	data.Description = protoMessage.Description
}

func (data *IssueType) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

func (data *IssueType) Validate() error {
	if data.Title == "" {
		return errors.New("title is required")
	}

	if data.SupportTypeID == 0 {
		return errors.New("support Type ID is required")
	}
	return nil
}

func (data *IssueType) Save(db *gorm.DB) (*IssueType, error) {
	err := db.Debug().Model(&IssueType{}).Create(&data).Error
	if err != nil {
		return &IssueType{}, err
	}
	return data, nil
}

func (data *IssueType) Find(db *gorm.DB, id uint) (*IssueType, error) {
	err := db.Debug().Model(&IssueType{}).Preload("SupportType").Where("id=?", id).Take(data).Error

	if err != nil {
		return &IssueType{}, err
	}

	return data, nil
}

func (data *IssueType) FindBySupportType(db *gorm.DB, id uint) (*IssueType, error) {
	err := db.Debug().Model(&IssueType{}).Preload("SupportType").Where("support_type_id=?", id).Take(data).Error

	if err != nil {
		return &IssueType{}, err
	}

	return data, nil
}

func (data *IssueType) FindAll(db *gorm.DB) ([]IssueType, error) {
	datas := []IssueType{}
	err := db.Debug().Model(&IssueType{}).Order("id desc").Find(&datas).Error

	if err != nil {
		return []IssueType{}, err
	}
	return datas, nil
}

func (data *IssueType) Update(db *gorm.DB) (*IssueType, error) {
	err := db.Debug().Model(&IssueType{}).Where("id=?", data.ID).Updates(data).Error
	if err != nil {
		return &IssueType{}, err
	}
	return data, nil
}
