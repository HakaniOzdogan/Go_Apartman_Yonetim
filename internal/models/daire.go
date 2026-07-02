package models

type Daire struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	DaireNo   string `gorm:"column:daire_no;size:10;not null" json:"daireNo"`
	Kat       int    `gorm:"not null" json:"kat"`
	Metrekare *int   `gorm:"column:metrekare" json:"metrekare"`
}

func (Daire) TableName() string {
	return "daireler"
}
