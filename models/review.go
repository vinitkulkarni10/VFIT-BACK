package models

import "gorm.io/gorm"

type Review struct {
    gorm.Model
    UserID uint `json:"user_id"`
    GymID  uint `json:"gym_id"`
    Rating int  `json:"rating"`
    Comment string `json:"comment" gorm:"type:text"`
}
