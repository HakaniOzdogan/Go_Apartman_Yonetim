package models

import "time"

type TalepDurum string

const (
	TalepDurumAcik    TalepDurum = "acik"
	TalepDurumIslemde TalepDurum = "islemde"
	TalepDurumKapali  TalepDurum = "kapali"
)

type Talep struct {
	ID                   uint          `gorm:"primaryKey" json:"id"`
	DaireID              uint          `gorm:"column:daire_id;not null" json:"daireId"`
	Daire                *Daire        `gorm:"foreignKey:DaireID" json:"daire,omitempty"`
	OlusturanKullaniciID uint          `gorm:"column:olusturan_kullanici_id;not null" json:"olusturanKullaniciId"`
	OlusturanKullanici   *Kullanici    `gorm:"foreignKey:OlusturanKullaniciID" json:"olusturanKullanici,omitempty"`
	Baslik               string        `gorm:"size:200;not null" json:"baslik"`
	Aciklama             string        `gorm:"not null" json:"aciklama"`
	Durum                TalepDurum    `gorm:"size:20;not null" json:"durum"`
	IsimGizli            bool          `gorm:"column:isim_gizli;not null;default:false" json:"isimGizli"`
	Yorumlar             []TalepYorumu `gorm:"foreignKey:TalepID" json:"yorumlar,omitempty"`
	CreatedAt            time.Time     `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedAt            time.Time     `gorm:"column:updated_at;not null" json:"updatedAt"`
}

func (Talep) TableName() string {
	return "talepler"
}
