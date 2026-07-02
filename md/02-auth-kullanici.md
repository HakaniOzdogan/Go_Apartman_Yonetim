# 02 — Auth & Kullanıcı Yönetimi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Login, JWT üretimi/doğrulaması ve rol bazlı yetkilendirme (yönetici/sakin ayrımı). Bu modül, sonraki tüm modüllerdeki "kim neyi görebilir/yapabilir" kurallarının temeli.

## Durum

🔄 Devam ediyor — kod tarafı bitti, tek açık karar kaldı (aşağıda).

## Bağımlılıklar

- [01-backend-altyapi](01-backend-altyapi.md) (tutarlı hata/response formatı için — zorunlu değil ama önce bitmesi iyi olur)

## Yapılacaklar

- [x] Password hashing stratejisi (bcrypt) — mevcut `kullanicilar.password_hash` doğrulandı: 60 karakter, bcrypt formatı (`$2a$`/`$2b$`/`$2y$` önekli)
- [x] `POST /login` endpoint'i (username + password → JWT) — `internal/services/auth_service.go`, `internal/handlers/auth_handler.go`
- [x] JWT üretme/doğrulama yardımcı fonksiyonları (`internal/auth/jwt.go`, secret `.env`'deki `JWT_SECRET`)
- [x] Auth middleware (`internal/middleware/auth_middleware.go`) — `Authorization: Bearer <token>` doğrulayıp `kullaniciId`/`role`'ü context'e koyuyor
- [x] Rol bazlı middleware (`internal/middleware/role_middleware.go`) — `RequireRole("yonetici")` gibi kullanılıyor
- [x] `GET /me` — giriş yapan kullanıcının kim olduğunu döner (auth middleware'in demo/gerçek kullanımı)
- [x] Yardımcı araç: `cmd/hashgen` — bir şifre alıp bcrypt hash'i üreten CLI (manuel kullanıcı eklerken işe yarıyor)
- [ ] **Karar bekliyor:** yeni sakin kullanıcıları kim oluşturuyor? Şimdilik `cmd/hashgen` ile hash üretip admin elle SQL'den ekliyor — ileride `POST /kullanicilar` (sadece admin) endpoint'i mi yazılacak, karar bekliyor.

## Notlar / Kararlar

- Roller sadece 2: `yonetici`, `sakin` (bkz. proje mimarisi kararları).
- JWT stateless seçildi çünkü Vue SPA + ayrı Go API mimarisine daha uygun (bkz. mimari tartışması).
- Login hatalarında "kullanıcı bulunamadı" ile "şifre yanlış" **bilerek aynı mesajı** dönüyor (user enumeration saldırısına karşı).
- Test sırasında `test_sakin`/`test_yonetici` adında geçici kullanıcılar oluşturulup silindi — kalıcı test verisi DB'de bırakılmadı.
