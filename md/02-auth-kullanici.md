# 02 — Auth & Kullanıcı Yönetimi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Login, JWT üretimi/doğrulaması ve rol bazlı yetkilendirme (yönetici/sakin ayrımı). Bu modül, sonraki tüm modüllerdeki "kim neyi görebilir/yapabilir" kurallarının temeli.

## Durum

☐ Yapılacak

## Bağımlılıklar

- [01-backend-altyapi](01-backend-altyapi.md) (tutarlı hata/response formatı için — zorunlu değil ama önce bitmesi iyi olur)

## Yapılacaklar

- [ ] Password hashing stratejisi (bcrypt) — mevcut `kullanicilar.password_hash` alanının nasıl dolduğunu doğrula (elle mi seed edildi, hash formatı ne)
- [ ] `POST /login` endpoint'i (username + password → JWT)
- [ ] JWT üretme/doğrulama yardımcı fonksiyonları (secret key `.env`'den)
- [ ] Auth middleware — gelen `Authorization: Bearer <token>` başlığını doğrulayıp kullanıcıyı `gin.Context`'e koyar
- [ ] Rol bazlı middleware (sadece yönetici / sadece sakin / ikisi de erişebilir)
- [ ] Karar bekliyor: yeni sakin kullanıcıları kim oluşturuyor? (Admin panelden mi ekliyor, yoksa kayıt formu mu olacak?)

## Notlar / Kararlar

- Roller sadece 2: `yonetici`, `sakin` (bkz. proje mimarisi kararları).
- JWT stateless seçildi çünkü Vue SPA + ayrı Go API mimarisine daha uygun (bkz. mimari tartışması).
