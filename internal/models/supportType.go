package models

import (
	"database/sql"
	"errors"
	"time"

	"github.com/jinzhu/gorm"

	pb "github.com/berrybytes/01cloud-support/pkg/proto"
)

type SupportType struct {
	gorm.Model
	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"null" json:"description"`
}

type SupportTypeAndIssueCount struct {
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	Issues    int       `json:"issues"`
	Assignees int       `json:"assignees"`
}

func (data *SupportType) FromGrpc(protoMessage *pb.CreateTicketGroupsRequest) {
	data.Title = protoMessage.Title
	data.Description = protoMessage.Description
}

func (data *SupportType) Prepare() {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
}

func (data *SupportType) Validate() error {
	if data.Title == "" {
		return errors.New("title is required")
	}
	return nil
}

func (data *SupportType) Save(db *gorm.DB) (*SupportType, error) {
	err := db.Debug().Model(&SupportType{}).Create(&data).Error
	if err != nil {
		return &SupportType{}, err
	}
	return data, nil
}

func (data *SupportType) Find(db *gorm.DB, id int64) (*SupportType, error) {
	err := db.Debug().Model(&SupportType{}).Where("id=?", id).Take(data).Error

	if err != nil {
		return &SupportType{}, err
	}

	return data, nil
}

func (data *SupportType) FindSupportTypeAndIssueCount(db *gorm.DB) (*[]SupportTypeAndIssueCount, error) {
	var support []SupportTypeAndIssueCount
	rows, err := db.Debug().Raw(`select title,
		created_at,
		(select count(*) from issue_types
		where support_type_id = st.id) issues,
		(select count(distinct(t.assigned_to)) from tickets t
		where t.support_type_id = st.id) assignees
		from support_types st`).Rows()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var sup SupportTypeAndIssueCount
		err = db.ScanRows(rows, &sup)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		support = append(support, sup)
	}
	if rows.Err() != nil {
		return nil, err
	}

	return &support, nil
}

func (data *SupportType) FindAll(db *gorm.DB) ([]SupportType, error) {
	datas := []SupportType{}
	err := db.Debug().Model(&SupportType{}).Order("id desc").Find(&datas).Error

	if err != nil {
		return []SupportType{}, err
	}
	return datas, nil
}

func (data *SupportType) Update(db *gorm.DB) (*SupportType, error) {
	err := db.Debug().Model(&SupportType{}).Where("id=?", data.ID).Updates(data).Error
	if err != nil {
		return &SupportType{}, err
	}
	return data, nil
}
