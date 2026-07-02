# 03 — Daire Yönetimi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Daireler üzerinde tam CRUD (create/read/update/delete). Diğer tüm modüller (aidat, talep, kullanıcı) `daireler` tablosuna bağımlı olduğu için erken tamamlanması gerekiyor.

## Durum

✅ Tamamlandı

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md) (sadece admin daire ekleyip silebilmeli)

## Yapılacaklar

- [x] `GET /daireler` — tüm daireleri listele (herkese açık)
- [x] `GET /daireler/:id` — tekil daire görüntüleme (herkese açık)
- [x] `POST /daireler` — yeni daire oluşturma (sadece admin, `router.Group` ile korunuyor)
- [x] `PATCH /daireler/:id` — kısmi güncelleme (sadece admin) — pointer alanlarla "gönderilmeyen alana dokunma" mantığı
- [x] `DELETE /daireler/:id` — daire silme (sadece admin) — `ON DELETE CASCADE` gerçek, test edilirken buna dikkat edildi (sadece testte oluşturulan geçici daire silindi, gerçek 3 daireye dokunulmadı)
- [x] Validasyon: `daireNo` zorunlu + max 10 karakter, `kat` zorunlu (pointer ile — `kat: 0` zemin kat olarak doğru kabul ediliyor), `metrekare` opsiyonel + min 1

## Notlar / Kararlar

- `/daireler` ve `/daireler/:id` (GET) herkese açık bırakıldı — okuma işlemi risk taşımıyor. Yazma işlemleri (`POST`/`PATCH`/`DELETE`) `router.Group("/daireler", AuthRequired, RequireRole("yonetici"))` ile korunuyor.
- **Bilinen bir şema eksikliği (bilerek dokunulmadı):** `daireler.daire_no` üzerinde `UNIQUE` constraint yok — teorik olarak iki daire aynı `daire_no`'ya sahip olabilir. Mevcut şemaya sadık kalma kararımız gereği şimdilik değiştirilmedi, ileride gerekirse ayrı bir migration ile eklenebilir.
- Test sırasında geçici `test_admin` kullanıcısı ve geçici bir test dairesi oluşturulup temizlendi.
