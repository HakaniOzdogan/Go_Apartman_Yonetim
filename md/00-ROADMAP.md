# Apartman Yönetim Sistemi — Yol Haritası

Bu dosya projenin geri kalanı için **master** dosyadır. Her modülün durumunu burada güncel tutuyoruz, detaylar kendi dosyalarında.

Durum sembolleri: `☐ Yapılacak` / `🔄 Devam ediyor` / `✅ Tamamlandı`

## Modül sırası ve durumu

| Sıra | Modül | Durum | Bağımlılık | Dosya |
|---|---|---|---|---|
| 1 | Backend Altyapı | 🔄 Devam ediyor (loglama kararı hariç bitti) | - | [01-backend-altyapi.md](01-backend-altyapi.md) |
| 2 | Auth & Kullanıcı Yönetimi | 🔄 Devam ediyor (kod bitti, 1 karar açık) | 1 | [02-auth-kullanici.md](02-auth-kullanici.md) |
| 3 | Daire Yönetimi | 🔄 Devam ediyor (listeleme hazır) | 2 | [03-daire-yonetimi.md](03-daire-yonetimi.md) |
| 4 | Aidat Sistemi | ☐ Yapılacak | 2, 3 | [04-aidat-sistemi.md](04-aidat-sistemi.md) |
| 5 | Talep Sistemi | ☐ Yapılacak | 2, 3 | [05-talep-sistemi.md](05-talep-sistemi.md) |
| 6 | Duyuru Sistemi | ☐ Yapılacak | 2 | [06-duyuru-sistemi.md](06-duyuru-sistemi.md) |
| 7 | WhatsApp Entegrasyonu | ☐ Yapılacak | 4, 5 | [07-whatsapp-entegrasyonu.md](07-whatsapp-entegrasyonu.md) |
| 8 | Ödeme/Dekont Eşleştirme | ☐ Yapılacak | 4, 7 | [08-odeme-eslestirme.md](08-odeme-eslestirme.md) |
| 9 | Frontend (Vue) | ☐ Yapılacak | 1, 2, 3 | [09-frontend-vue.md](09-frontend-vue.md) |

## Şimdiye kadar tamamlananlar (bu listenin dışında, temel iskelet)

- Go modülü, Gin sunucusu, `.env` ile Postgres/GORM bağlantısı
- Mevcut DB şemasına karşılık gelen modeller (`Daire`, `Kullanici`, `Aidat`, `Talep`, `TalepYorumu`)
- Şema yedeği: `migrations/0001_init_schema.sql`
- İlk uçtan uca endpoint: `GET /daireler` (handler → service → repository katmanlarıyla)

## Genel notlar / dikkat edilecekler

- **WhatsApp modülü kod olarak 7. sırada ama Meta Business hesabı doğrulama süreci günler sürebilir** — bu kurulum işini (Meta Developer hesabı, işletme doğrulaması, telefon numarası kaydı) kod tarafını beklemeden şimdiden başlatmak mantıklı.
- **Talep sistemi modülünde şema değişikliği var**: mevcut `talepler` tablosunda anonimlik/görünürlük alanı yok, `migrations/0002_*.sql` ile eklenecek.
- **Duyuru sistemi tablosu DB'de hiç yok**, sıfırdan migration + model + CRUD gerekiyor.
- Her modül dosyasında iş bittikçe ilgili checklist maddesi işaretlenecek ve bu tablodaki durum güncellenecek.
