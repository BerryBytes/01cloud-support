package models

import "github.com/jinzhu/gorm"

type User struct {
	gorm.Model
	FirstName string `gorm:"size:255;not null;" json:"first_name,omitempty"`
	LastName  string `gorm:"size:255;not null;" json:"last_name,omitempty"`
	Email     string `gorm:"size:255;not null;unique" json:"email,omitempty"`
	Image     string `gorm:"size:255;null;" json:"image,omitempty"`
	IsAdmin   bool   `gorm:"not null;default:false" json:"is_admin,omitempty"`
}

func (u *User) FindAdmin(db *gorm.DB) ([]User, error) {
	users := []User{}
	err := db.Debug().Model(&User{}).Order("id desc").Where("is_admin=?", true).Find(&users).Error
	if err != nil {
		return []User{}, err
	}
	return users, err
}

func (u *User) Find(db *gorm.DB, id uint) (User, error) {
	user := User{}
	err := db.Debug().Model(&User{}).Where("id=?", id).Find(&user).Error

	if err != nil {
		return User{}, err
	}
	return user, err
}
