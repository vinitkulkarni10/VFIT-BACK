package models

import "gorm.io/gorm"

type Sport struct {
	gorm.Model
	Name        string `json:"name" gorm:"unique;not null"`
	Description string `json:"description"`
	Slug        string `json:"slug" gorm:"unique"`
}
