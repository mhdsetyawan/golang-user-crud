package entities

import (
	"time"
)

type User struct {
	ID            int         `json:"cst_id" gorm:"primaryKey;column:cst_id"`
	NationalityID int         `json:"nationality_id" gorm:"column:nationality_id"`
	Nationality   Nationality `json:"nationality" gorm:"foreignKey:NationalityID"`
	Name          string      `json:"cst_name" gorm:"column:cst_name"`
	DOB           time.Time   `json:"cst_dob" gorm:"column:cst_dob"`
	PhoneNumber   string      `json:"cst_phoneNum" gorm:"column:cst_phoneNum"`
	Email         string      `json:"cst_email" gorm:"column:cst_email"`
	FamilyList    []Family    `json:"family_list" gorm:"foreignKey:cst_id"`
}

func (User) TableName() string {
	return "customers"
}
