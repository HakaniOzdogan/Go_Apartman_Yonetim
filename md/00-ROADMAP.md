# Apartman Yönetim Sistemi — Yol Haritası

Bu dosya projenin geri kalanı için **master** dosyadır. Her modülün durumunu burada güncel tutuyoruz, detaylar kendi dosyalarında.

Durum sembolleri: `☐ Yapılacak` / `🔄 Devam ediyor` / `✅ Tamamlandı`

## Modül sırası ve durumu

| Sıra | Modül | Durum | Bağımlılık | Dosya |
|---|---|---|---|---|
| 1 | Backend Altyapı | 🔄 Devam ediyor (loglama kararı hariç bitti) | - | [01-backend-altyapi.md](01-backend-altyapi.md) |
| 2 | Auth & Kullanıcı Yönetimi | ✅ Tamamlandı | 1 | [02-auth-kullanici.md](02-auth-kullanici.md) |
| 3 | Daire Yönetimi | ✅ Tamamlandı | 2 | [03-daire-yonetimi.md](03-daire-yonetimi.md) |
| 4 | Aidat Sistemi | ✅ Tamamlandı | 2, 3 | [04-aidat-sistemi.md](04-aidat-sistemi.md) |
| 5 | Talep Sistemi | ✅ Tamamlandı | 2, 3 | [05-talep-sistemi.md](05-talep-sistemi.md) |
| 6 | Duyuru Sistemi | ✅ Tamamlandı | 2 | [06-duyuru-sistemi.md](06-duyuru-sistemi.md) |
| 7 | WhatsApp Entegrasyonu | ⏸ Ertelendi (bkz. not) | 4, 5 | [07-whatsapp-entegrasyonu.md](07-whatsapp-entegrasyonu.md) |
| 8 | Ödeme/Dekont Eşleştirme | ⏸ Ertelendi (7'ye bağımlı) | 4, 7 | [08-odeme-eslestirme.md](08-odeme-eslestirme.md) |
| 9 | Frontend (Vue) | ✅ Tamamlandı (sıra öne alınmıştı) | 1, 2, 3 | [09-frontend-vue.md](09-frontend-vue.md) |
| 10 | **Eksikler ve Teknik Borç (master envanter)** | ☐ Planlandı, uygulanmadı | - | [10-eksikler-ve-teknik-borc.md](10-eksikler-ve-teknik-borc.md) |

## Şimdiye kadar tamamlananlar (bu listenin dışında, temel iskelet)

- Go modülü, Gin sunucusu, `.env` ile Postgres/GORM bağlantısı
- Mevcut DB şemasına karşılık gelen modeller (`Daire`, `Kullanici`, `Aidat`, `Talep`, `TalepYorumu`)
- Şema yedeği: `migrations/0001_init_schema.sql`
- İlk uçtan uca endpoint: `GET /daireler` (handler → service → repository katmanlarıyla)

## Genel notlar / dikkat edilecekler

- **2026-07-02 karar:** WhatsApp (Modül 07) ve ona bağımlı Ödeme Eşleştirme (Modül 08) ertelendi, sıra Frontend'e (Modül 09) verildi — önce çalışan bir uygulama (login + admin/sakin panelleri) ortaya çıksın istendi. WhatsApp'a dönüldüğünde Meta Business hesabı doğrulama sürecinin (günler sürebilir) kod tarafından bağımsız erkenden başlatılması hâlâ öneriliyor.
- **2026-07-02 (devam):** "Projenin tamamen bitmesi" için 4 modüllük detaylı bir kalite planı tartışıldı ama kullanıcı "detayları sonra düşünürüz, önce ana fonksiyonları görelim" dedi. Sadece **Kullanıcı Yönetimi** (en kritik olan) doğrudan uygulandı ve Modül 02'ye eklendi.
- **2026-07-02 (devam 2):** Kalan tüm eksikler (WhatsApp/Ödeme dışında) tek bir envanterde topluca listelendi ve önceliklendirildi → [10-eksikler-ve-teknik-borc.md](10-eksikler-ve-teknik-borc.md). Bundan sonra "sırada ne var" sorusunun cevabı için önce o dosyaya bakılmalı.
- Production'a alma (deployment/HTTPS/secret yönetimi) şimdilik kapsam dışı bırakıldı — proje yerel/öğrenme amaçlı kalacak (detay: [10-eksikler-ve-teknik-borc.md](10-eksikler-ve-teknik-borc.md) Kategori E).
- **Talep sistemi modülünde şema değişikliği var**: mevcut `talepler` tablosunda anonimlik/görünürlük alanı yok, `migrations/0002_*.sql` ile eklenecek.
- **Duyuru sistemi tablosu DB'de hiç yok**, sıfırdan migration + model + CRUD gerekiyor.
- Her modül dosyasında iş bittikçe ilgili checklist maddesi işaretlenecek ve bu tablodaki durum güncellenecek.
