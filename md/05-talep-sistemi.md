# 05 — Talep Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Sakinlerin talep/şikayet oluşturabildiği, tüm sakinlerin görebildiği ama gönderen kişinin ismini isteğe bağlı gizleyebildiği bir ortak pano. Yorum (`talep_yorumlari`) ile talep üzerinde konuşma.

## Durum

☐ Yapılacak

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

## Yapılacaklar

- [ ] **Şema migration** (`migrations/0002_talep_anonimlik.sql`): `talepler` tablosuna görünürlük/anonimlik alanı ekle (örn. `isim_gizli boolean not null default false`)
- [ ] `POST /talepler` — talep oluşturma, oluştururken `isim_gizli` seçimi
- [ ] `GET /talepler` — tüm sakinler görebilir; `isim_gizli = true` olan taleplerde oluşturan bilgisi sadece admin'e gösterilir, diğer sakinlere gizlenir
- [ ] `PATCH /talepler/:id` — durum güncelleme (`acik` / `islemde` / `kapali`, sadece admin)
- [ ] `POST /talepler/:id/yorumlar` — talebe yorum ekleme
- [ ] `GET /talepler/:id` — tekil talep + yorumları

## Notlar / Kararlar

- Görünürlük kuralı netleşti: mesajlar herkese açık, sadece **gönderen kişinin ismi** gizlenebiliyor (talebin kendisi her zaman herkese görünür) — bkz. proje kapsamı tartışması.
- Mevcut şemada bu alan yok, ilk migration dosyamız (`0001_init_schema.sql`) sadece mevcut durumun yedeğiydi — bu, üzerine eklediğimiz ilk gerçek migration olacak.
