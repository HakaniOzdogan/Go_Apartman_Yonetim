package models

import "time"

type Aidat struct {
	ID          uint       `gorm:"primaryKey"`
	DaireID     uint       `gorm:"column:daire_id;not null"`
	Daire       Daire      `gorm:"foreignKey:DaireID"`
	DonemAy     int        `gorm:"column:donem_ay;not null"`
	DonemYil    int        `gorm:"column:donem_yil;not null"`
	Tutar       float64    `gorm:"type:numeric(10,2);not null"`
	OdendiMi    bool       `gorm:"column:odendi_mi;not null;default:false"`
	OdemeTarihi *time.Time `gorm:"column:odeme_tarihi"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null"`
}

func (Aidat) TableName() string {
	return "aidatlar"
}
