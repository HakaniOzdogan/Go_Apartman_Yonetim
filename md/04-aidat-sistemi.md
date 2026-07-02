# 04 — Aidat Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Aidat tanımlama, listeleme ve ödeme durumu takibi. İleride WhatsApp'tan gelen dekontların otomatik eşleştirileceği hedef bu modül olacak (bkz. [08-odeme-eslestirme](08-odeme-eslestirme.md)).

## Durum

✅ Tamamlandı

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

## Yapılacaklar

- [x] Admin dönem bazlı aidat oluşturma — tekil (`POST /aidatlar`) ve toplu, tüm dairelere (`POST /aidatlar/topluca`)
- [x] `GET /aidatlar` — admin tüm aidatları görür (opsiyonel filtrelerle), sakin sadece kendi dairesininkini görür (`AidatService.GetAidatlarForUser` içindeki rol kuralı)
- [x] `PATCH /aidatlar/:id` — admin ödendi/ödenmedi işaretleme, `odeme_tarihi` otomatik set/temizleniyor
- [x] Filtreleme: `?donemAy=&donemYil=&odendiMi=` (herkes), `?daireId=` (sadece admin) — query string üzerinden
- [x] Unique constraint (`daire_id, donem_ay, donem_yil`) ihlali yakalanıp `409 Conflict` + anlamlı mesaj olarak dönüyor (`isUniqueViolation`, Postgres `23505` kodu)
- [x] `DELETE /aidatlar/:id` — yanlışlıkla oluşturulan bir aidat kaydının elle silinebilmesi (sadece admin) — WhatsApp/otomatik eşleştirme (Modül 07/08) ertelendiği için, aidat yönetiminin tamamen elle (oluştur/işaretle/sil) yapılabilmesi gerekiyordu

## Notlar / Kararlar

- **`Aidat.Tutar` artık `decimal.Decimal`** (`shopspring/decimal`), `float64` değil — para hassasiyeti için modül başında karar verildi. JSON'da string olarak görünüyor (`"tutar":"750"`) — Vue tarafı bunu yazarken hatırlanacak (bkz. [09-frontend-vue](09-frontend-vue.md)).
- Ödeme takibi hâlâ ayrı bir "Ödeme" tablosu değil, doğrudan `aidatlar.odendi_mi` + `odeme_tarihi` üzerinden. WhatsApp entegrasyonu geldiğinde bunun yeterli olup olmadığı 08 numaralı modülde tekrar değerlendirilecek.
- **Test sırasında bulunan ve düzeltilen bir hata:** `Aidat.Daire`, `Talep.Daire`, `Talep.OlusturanKullanici`, `TalepYorumu.Talep`, `TalepYorumu.Kullanici` alanları `json:"...,omitempty"` ile işaretliydi ama pointer olmadıkları için `omitempty` hiç çalışmıyordu (Go'nun `encoding/json`'ı düz struct'ları asla "boş" saymaz). Hepsi `*Daire`/`*Kullanici`/`*Talep` pointer'a çevrildi, artık ilişki preload edilmediğinde JSON'da hiç görünmüyorlar.
