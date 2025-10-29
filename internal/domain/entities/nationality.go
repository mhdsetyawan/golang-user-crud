package entities

type Nationality struct {
	ID   int    `json:"nationality_id" gorm:"primaryKey;column:nationality_id"`
	Name string `json:"nationality_name" gorm:"column:nationality_name"`
	Code string `json:"nationality_code" gorm:"column:nationality_code"`
}

func (Nationality) TableName() string {
	return "nationalities"
}
