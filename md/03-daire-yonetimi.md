# 03 — Daire Yönetimi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Daireler üzerinde tam CRUD (create/read/update/delete). Diğer tüm modüller (aidat, talep, kullanıcı) `daireler` tablosuna bağımlı olduğu için erken tamamlanması gerekiyor.

## Durum

🔄 Devam ediyor — `GET /daireler` (listeleme) tamamlandı.

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md) (sadece admin daire ekleyip silebilmeli)

## Yapılacaklar

- [x] `GET /daireler` — tüm daireleri listele
- [ ] `GET /daireler/:id` — tekil daire görüntüleme
- [ ] `POST /daireler` — yeni daire oluşturma (sadece admin)
- [ ] `PATCH /daireler/:id` — daire güncelleme (sadece admin)
- [ ] `DELETE /daireler/:id` — daire silme (sadece admin, `ON DELETE CASCADE` ile bağlı aidat/talep/kullanıcı etkisini hatırla)
- [ ] Validasyon: `daire_no` boş olamaz, `kat` ve `metrekare` mantıklı aralıkta olmalı

## Notlar / Kararlar

- Şu an yetkilendirme olmadığı için `/daireler` herkese açık — 02 numaralı modül bitince buraya admin-only middleware eklenecek.
