package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Aidat struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	DaireID     uint            `gorm:"column:daire_id;not null" json:"daireId"`
	Daire       *Daire          `gorm:"foreignKey:DaireID" json:"daire,omitempty"`
	DonemAy     int             `gorm:"column:donem_ay;not null" json:"donemAy"`
	DonemYil    int             `gorm:"column:donem_yil;not null" json:"donemYil"`
	Tutar       decimal.Decimal `gorm:"column:tutar;type:numeric(10,2);not null" json:"tutar"`
	OdendiMi    bool            `gorm:"column:odendi_mi;not null;default:false" json:"odendiMi"`
	OdemeTarihi *time.Time      `gorm:"column:odeme_tarihi" json:"odemeTarihi"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null" json:"createdAt"`
}

func (Aidat) TableName() string {
	return "aidatlar"
}
