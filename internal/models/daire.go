package models

type Daire struct {
	ID        uint   `gorm:"primaryKey"`
	DaireNo   string `gorm:"column:daire_no;size:10;not null"`
	Kat       int    `gorm:"not null"`
	Metrekare *int   `gorm:"column:metrekare"`
}

func (Daire) TableName() string {
	return "daireler"
}
