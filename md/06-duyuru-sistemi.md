# 06 — Duyuru Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Elektrik kesintisi gibi apartman geneli duyuruları admin'in yayınlayıp tüm sakinlerin görebildiği sistem.

## Durum

✅ Tamamlandı

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)

## Yapılacaklar

- [x] **Şema migration** (`migrations/0003_duyurular.sql`): `duyurular` tablosu oluşturuldu (`id`, `baslik`, `icerik`, `olusturan_kullanici_id`, `created_at`)
- [x] `internal/models/duyuru.go` — model + `TableName()`
- [x] `POST /duyurular` — sadece admin oluşturabilir
- [x] `GET /duyurular` — herkes okuyabilir (auth bile gerekmiyor, `/daireler` ile aynı desen)
- [x] `DELETE /duyurular/:id` — sadece admin

## Notlar / Kararlar

- Bu tablo DB'de hiç yok, diğer modüllerin aksine sıfırdan kuruluyor — mevcut şemayla karıştırılmaması için ayrı migration numarası (0003) kullanılacak.
- İleride WhatsApp entegrasyonu geldiğinde duyurular otomatik olarak WhatsApp'a da gönderilebilir (bkz. [07-whatsapp-entegrasyonu](07-whatsapp-entegrasyonu.md)) — bu bağlantı o modülde detaylandırılacak.
