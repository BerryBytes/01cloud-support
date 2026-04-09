package models

import "github.com/jinzhu/gorm"

type Environment struct {
	gorm.Model
	Name string `gorm:"size:255;not null;" json:"name"`
}
