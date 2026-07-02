package models

import "time"

type TalepYorumu struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	TalepID     uint       `gorm:"column:talep_id;not null" json:"talepId"`
	Talep       *Talep     `gorm:"foreignKey:TalepID" json:"talep,omitempty"`
	KullaniciID uint       `gorm:"column:kullanici_id;not null" json:"kullaniciId"`
	Kullanici   *Kullanici `gorm:"foreignKey:KullaniciID" json:"kullanici,omitempty"`
	Yorum       string     `gorm:"not null" json:"yorum"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null" json:"createdAt"`
}

func (TalepYorumu) TableName() string {
	return "talep_yorumlari"
}
