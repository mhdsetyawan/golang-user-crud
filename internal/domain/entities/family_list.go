package entities

import "time"

type Family struct {
	ID         int       `json:"fl_id" gorm:"primaryKey;column:fl_id"`
	CustomerID int       `json:"cst_id" gorm:"column:cst_id"`
	Relation   string    `json:"fl_relation" gorm:"column:fl_relation"`
	Name       string    `json:"fl_name" gorm:"column:fl_name"`
	DOB        time.Time `json:"fl_dob" gorm:"column:fl_dob"`
}

func (Family) TableName() string {
	return "family_lists"
}
