package models

import "time"

type TalepDurum string

const (
	TalepDurumAcik    TalepDurum = "acik"
	TalepDurumIslemde TalepDurum = "islemde"
	TalepDurumKapali  TalepDurum = "kapali"
)

type Talep struct {
	ID                   uint       `gorm:"primaryKey"`
	DaireID              uint       `gorm:"column:daire_id;not null"`
	Daire                Daire      `gorm:"foreignKey:DaireID"`
	OlusturanKullaniciID uint       `gorm:"column:olusturan_kullanici_id;not null"`
	OlusturanKullanici   Kullanici  `gorm:"foreignKey:OlusturanKullaniciID"`
	Baslik               string     `gorm:"size:200;not null"`
	Aciklama             string     `gorm:"not null"`
	Durum                TalepDurum `gorm:"size:20;not null"`
	CreatedAt            time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt            time.Time  `gorm:"column:updated_at;not null"`
}

func (Talep) TableName() string {
	return "talepler"
}
