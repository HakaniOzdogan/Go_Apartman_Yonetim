# 01 — Backend Altyapı

[← Master roadmap](00-ROADMAP.md)

## Amaç

Diğer tüm modüllerin üzerine inşa edileceği ortak standartları kurmak: JSON response formatı, hata formatı, loglama. Bunu en başta düzeltmezsek her modülde farklı şekilde hata/response yazıp sonradan hepsini tekrar düzeltmemiz gerekir.

## Durum

☐ Yapılacak

## Bağımlılıklar

Yok — mevcut `GET /daireler` endpoint'i üzerinden yapılabilir.

## Yapılacaklar

- [ ] Modellere `json` struct tag'leri ekle (şu an `ID`, `DaireNo` gibi PascalCase dönüyor, Vue tarafı camelCase bekleyecek)
- [ ] Ortak hata response yapısı belirle (şu an handler'da elle `gin.H{"error": "..."}` yazılıyor, tutarlı bir yapıya taşınacak)
- [ ] Gin'i `release` moduna alma stratejisi (şu an her başlatmada "running in debug mode" uyarısı çıkıyor, `.env` üzerinden `GIN_MODE` kontrolü eklenecek)
- [ ] Trusted proxies uyarısını çözme (`router.SetTrustedProxies(...)`)
- [ ] Loglama: Gin'in varsayılan logger'ı yeterli mi yoksa yapılandırılmış (structured) log mı istiyoruz — karar bekliyor

## Notlar / Kararlar

- Bu modül küçük ama etkisi büyük, öncelik olarak ilk sırada.
