# 04 — Aidat Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Aidat tanımlama, listeleme ve ödeme durumu takibi. İleride WhatsApp'tan gelen dekontların otomatik eşleştirileceği hedef bu modül olacak (bkz. [08-odeme-eslestirme](08-odeme-eslestirme.md)).

## Durum

☐ Yapılacak

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

## Yapılacaklar

- [ ] Admin dönem bazlı aidat oluşturma (tek daire için veya tüm daireler için toplu)
- [ ] `GET /aidatlar` — admin tüm aidatları görür, sakin sadece kendi dairesininkini görür
- [ ] `PATCH /aidatlar/:id` — admin elle ödendi/ödenmedi işaretleme + `odeme_tarihi` set etme
- [ ] Filtreleme: dönem (ay/yıl), daire, ödenme durumu
- [ ] `aidatlar_daire_id_donem_ay_donem_yil_key` unique constraint'ini uygulama kodunda da öngörme (aynı daire+dönem için ikinci kayıt oluşturulmaya çalışılırsa anlamlı hata dönmeli)

## Notlar / Kararlar

- `Aidat.Tutar` alanı şu an `float64` (bkz. `internal/models/aidat.go`) — para hesaplarında ondalık hassasiyet sorunu çıkabilir. Bu modüle başlarken `shopspring/decimal`'e geçip geçmeyeceğimize karar verilecek.
- Ödeme takibi şu an ayrı bir "Ödeme" tablosu değil, doğrudan `aidatlar.odendi_mi` + `odeme_tarihi` üzerinden. WhatsApp entegrasyonu geldiğinde bunun yeterli olup olmadığı 08 numaralı modülde tekrar değerlendirilecek.
