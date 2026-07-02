# 06 — Duyuru Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Elektrik kesintisi gibi apartman geneli duyuruları admin'in yayınlayıp tüm sakinlerin görebildiği sistem.

## Durum

☐ Yapılacak

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)

## Yapılacaklar

- [ ] **Şema migration** (`migrations/0003_duyurular.sql`): `duyurular` tablosu oluştur (öneri: `id`, `baslik`, `icerik`, `olusturan_kullanici_id`, `created_at`)
- [ ] `internal/models/duyuru.go` — model + `TableName()`
- [ ] `POST /duyurular` — sadece admin oluşturabilir
- [ ] `GET /duyurular` — herkes okuyabilir
- [ ] `DELETE /duyurular/:id` — sadece admin

## Notlar / Kararlar

- Bu tablo DB'de hiç yok, diğer modüllerin aksine sıfırdan kuruluyor — mevcut şemayla karıştırılmaması için ayrı migration numarası (0003) kullanılacak.
- İleride WhatsApp entegrasyonu geldiğinde duyurular otomatik olarak WhatsApp'a da gönderilebilir (bkz. [07-whatsapp-entegrasyonu](07-whatsapp-entegrasyonu.md)) — bu bağlantı o modülde detaylandırılacak.
