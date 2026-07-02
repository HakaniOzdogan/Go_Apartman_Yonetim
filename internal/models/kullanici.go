package models

type Rol string

const (
	RolYonetici Rol = "yonetici"
	RolSakin    Rol = "sakin"
)

type Kullanici struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	AdSoyad      string `gorm:"column:ad_soyad;size:100;not null" json:"adSoyad"`
	Username     string `gorm:"size:50;not null;unique" json:"username"`
	PasswordHash string `gorm:"column:password_hash;not null" json:"-"`
	Role         Rol    `gorm:"size:20;not null" json:"role"`
	DaireID      *uint  `gorm:"column:daire_id" json:"daireId"`
	Daire        *Daire `gorm:"foreignKey:DaireID" json:"daire,omitempty"`
}

func (Kullanici) TableName() string {
	return "kullanicilar"
}
