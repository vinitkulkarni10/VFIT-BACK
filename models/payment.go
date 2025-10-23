package models

import "gorm.io/gorm"

type Payment struct {
    gorm.Model
    BookingID uint   `json:"booking_id"`
    TxnID     string `json:"txn_id" gorm:"type:varchar(150)"`
    Amount    float64 `json:"amount"`
    Status    string  `json:"status" gorm:"type:varchar(50)"`
}
