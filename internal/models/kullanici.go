package models

type Rol string

const (
	RolYonetici Rol = "yonetici"
	RolSakin    Rol = "sakin"
)

type Kullanici struct {
	ID           uint   `gorm:"primaryKey"`
	AdSoyad      string `gorm:"column:ad_soyad;size:100;not null"`
	Username     string `gorm:"size:50;not null;unique"`
	PasswordHash string `gorm:"column:password_hash;not null"`
	Role         Rol    `gorm:"size:20;not null"`
	DaireID      *uint  `gorm:"column:daire_id"`
	Daire        *Daire `gorm:"foreignKey:DaireID"`
}

func (Kullanici) TableName() string {
	return "kullanicilar"
}
