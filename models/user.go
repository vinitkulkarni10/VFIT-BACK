package models

import "gorm.io/gorm"

type User struct {
    gorm.Model
    Name     string `json:"name" gorm:"type:varchar(100)"`
    Email    string `json:"email" gorm:"uniqueIndex;type:varchar(100)"`
    Password string `json:"password" gorm:"type:varchar(255)"`
    Role     string `json:"role" gorm:"type:varchar(20)"` // CUSTOMER / PARTNER / ADMIN
}
