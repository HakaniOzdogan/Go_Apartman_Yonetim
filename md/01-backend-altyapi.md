# 01 — Backend Altyapı

[← Master roadmap](00-ROADMAP.md)

## Amaç

Diğer tüm modüllerin üzerine inşa edileceği ortak standartları kurmak: JSON response formatı, hata formatı, loglama. Bunu en başta düzeltmezsek her modülde farklı şekilde hata/response yazıp sonradan hepsini tekrar düzeltmemiz gerekir.

## Durum

🔄 Devam ediyor — temel işler bitti, loglama kararı bekliyor.

## Bağımlılıklar

Yok — mevcut `GET /daireler` endpoint'i üzerinden yapıldı.

## Yapılacaklar

- [x] Modellere `json` struct tag'leri ekle (camelCase) — `PasswordHash` alanına bilerek `json:"-"` konuldu, ilişki alanlarına `,omitempty`
- [x] Ortak hata response yapısı (`internal/handlers/response.go` içinde paket-özel `respondError` helper'ı)
- [x] Gin'i `release` moduna alma stratejisi — `.env`'deki `GIN_MODE` → `config.Load()` → `gin.SetMode(cfg.GinMode)` (main.go içinde elle çağrılıyor, çünkü Gin'in kendi otomatik env okuması bizim `godotenv.Load()`'umuzdan önce çalışıyor)
- [x] Trusted proxies uyarısını çözme (`router.SetTrustedProxies(nil)`)
- [ ] Loglama: Gin'in varsayılan logger'ı yeterli mi yoksa yapılandırılmış (structured) log mı istiyoruz — karar bekliyor, ileride gerekirse tekrar gündeme gelecek
- [x] CORS desteği (`gin-contrib/cors`) — Modül 09 (Frontend) başlarken eklendi, `.env`'deki `FRONTEND_ORIGIN` ile hangi origin'e izin verileceği kontrol ediliyor

## Notlar / Kararlar

- Bu modül küçük ama etkisi büyük, öncelik olarak ilk sırada.
