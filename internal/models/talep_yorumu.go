package models

import "time"

type TalepYorumu struct {
	ID          uint      `gorm:"primaryKey"`
	TalepID     uint      `gorm:"column:talep_id;not null"`
	Talep       Talep     `gorm:"foreignKey:TalepID"`
	KullaniciID uint      `gorm:"column:kullanici_id;not null"`
	Kullanici   Kullanici `gorm:"foreignKey:KullaniciID"`
	Yorum       string    `gorm:"not null"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
}

func (TalepYorumu) TableName() string {
	return "talep_yorumlari"
}
