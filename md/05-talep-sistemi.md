# 05 — Talep Sistemi

[← Master roadmap](00-ROADMAP.md)

## Amaç

Sakinlerin talep/şikayet oluşturabildiği, tüm sakinlerin görebildiği ama gönderen kişinin ismini isteğe bağlı gizleyebildiği bir ortak pano. Yorum (`talep_yorumlari`) ile talep üzerinde konuşma.

## Durum

✅ Tamamlandı

## Bağımlılıklar

- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

## Yapılacaklar

- [x] **Şema migration** (`migrations/0002_talep_anonimlik.sql`): `talepler.isim_gizli boolean not null default false` eklendi ve gerçek DB'ye uygulandı
- [x] `POST /talepler` — talep oluşturma; `DaireID`/`OlusturanKullaniciID` kullanıcının kendi bilgisinden otomatik dolduruluyor, admin'in (daire'si olmadığı için) talep oluşturamaması bilerek engellendi
- [x] `GET /talepler` — tüm sakinler görebilir; `isim_gizli = true` olan taleplerde oluşturan bilgisi sadece admin'e gösterilir (`TalepService.gizleGerekiyorsaTemizle`)
- [x] `PATCH /talepler/:id` — durum güncelleme (`acik`/`islemde`/`kapali`, sadece admin, `binding:"oneof=..."` ile HTTP sınırında da doğrulanıyor)
- [x] `POST /talepler/:id/yorumlar` — talebe yorum ekleme (herkes)
- [x] `GET /talepler/:id` — tekil talep + yorumları (`Preload("Yorumlar.Kullanici")` ile iç içe yükleniyor)

## Notlar / Kararlar

- Görünürlük kuralı netleşti ve doğrulandı: mesajlar herkese açık, sadece **gönderen kişinin ismi** gizlenebiliyor (talebin kendisi her zaman herkese görünür) — bkz. proje kapsamı tartışması.
- Kimlik gizleme, response'tan `OlusturanKullaniciID`'yi `0`'a, `OlusturanKullanici`'yi `nil`'e çevirerek yapılıyor — sansürlü kopya sadece görüntüleme için, `UpdateDurum`/`CreateYorum` gibi iç işlemler her zaman admin gibi (sansürsüz) veriyle çalışıyor.
- Test edildi: farklı daireden bir sakin, `isim_gizli=true` bir talepte kimliği hiç göremiyor; admin her zaman görüyor; `isim_gizli=false` talepte herkes görüyor.
