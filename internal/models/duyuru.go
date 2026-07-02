package models

import "time"

type Duyuru struct {
	ID                   uint       `gorm:"primaryKey" json:"id"`
	Baslik               string     `gorm:"size:200;not null" json:"baslik"`
	Icerik               string     `gorm:"not null" json:"icerik"`
	OlusturanKullaniciID uint       `gorm:"column:olusturan_kullanici_id;not null" json:"olusturanKullaniciId"`
	OlusturanKullanici   *Kullanici `gorm:"foreignKey:OlusturanKullaniciID" json:"olusturanKullanici,omitempty"`
	CreatedAt            time.Time  `gorm:"column:created_at;not null" json:"createdAt"`
}

func (Duyuru) TableName() string {
	return "duyurular"
}
