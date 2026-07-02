# 10 — Eksikler ve Teknik Borç (Master Eksik Listesi)

[← Master roadmap](00-ROADMAP.md)

## Amaç

Şu ana kadar tamamlanan modüllerin (01-06, 09) ötesinde, sistemin "gerçekten bitmiş" sayılması için hâlâ eksik olan her şeyi **tek bir yerde, önceliklendirilmiş** şekilde toplamak. `00-ROADMAP.md`'deki dağınık notların konsolide edilmiş hali.

## Durum

☐ Planlama aşamasında — hiçbir madde henüz uygulanmadı (bu dosya sadece envanter).

## Genel özet

| Alan | Durum |
|---|---|
| Temel CRUD (Daire, Aidat, Talep, Duyuru, Kullanıcı) | ✅ Çalışıyor, gerçek tarayıcıda test edildi |
| Arayüz tasarımı | ✅ Yenilendi (kenar çubuğu, kart düzeni, tema) |
| WhatsApp + Ödeme Eşleştirme | ⏸ Tamamen ertelendi, hiç kod yok |
| Otomatik test | ❌ Sıfır — hiç `_test.go` dosyası yok |
| Production'a hazırlık | ⏸ Kapsam dışı bırakıldı (yerel/öğrenme amaçlı kalacak) |

---

## A. Ertelenmiş büyük modüller

### A1. WhatsApp Entegrasyonu
Detay: [07-whatsapp-entegrasyonu.md](07-whatsapp-entegrasyonu.md)
- Meta Business hesabı + doğrulanmış telefon numarası kurulumu (kod dışı, günler sürebilir — henüz başlatılmadı)
- Webhook alma, mesaj gönderme, template onayı

### A2. Ödeme/Dekont Eşleştirme
Detay: [08-odeme-eslestirme.md](08-odeme-eslestirme.md)
- A1'e bağımlı, o olmadan başlanamaz
- Dekont görsellerinin saklanma stratejisi henüz karara bağlanmadı

---

## B. Backend'de gerçek eksikler

### B1. Sunucu taraflı sayfalama (pagination) yok
Şu an `GET /aidatlar`, `/talepler`, `/duyurular`, `/daireler`, `/kullanicilar` her zaman **tüm** kayıtları tek seferde dönüyor. Frontend'de gördüğün "sayfalama", PrimeVue DataTable'ın **client-side** paginator'ı — yani veri zaten tarayıcıya tam olarak inmiş, sadece görüntüde bölünüyor. Bina küçükken sorun değil, veri birkaç yüz/bin kayda çıkınca her sayfa yüklemesinde gereksiz büyük payload taşınmış olur.
- **Çözüm:** `?page=&pageSize=` query param'ları + response'ta `{"data": [...], "total": N}` formatı.

### B2. Aidat/Talep filtre parametreleri frontend'den hiç gönderilmiyor
Backend `donemAy`/`donemYil`/`odendiMi`/`daireId` filtrelerini destekliyor (`AidatFilter`) ama `AidatlarView.vue` hâlâ düz `apiClient.get('/aidatlar')` çağırıyor, hiçbir filtre UI'ı yok. Yani **backend kapasitesi var, frontend hiç kullanmıyor.**

### B3. Talep silme (DELETE) yok
Sadece durum değiştirme (`PATCH`) var. Yanlışlıkla oluşturulmuş/anlamsız bir talebin admin tarafından tamamen silinmesi gerekebilir.

### B4. Duyuru güncelleme (PATCH) yok
Sadece oluşturma ve silme var. Bir yazım hatasını düzeltmek için duyuruyu silip yeniden oluşturmak gerekiyor.

### B5. `daireler.daire_no` üzerinde `UNIQUE` constraint yok
Test sırasında pratikte de doğrulandı: aynı `daire_no` ile iki kayıt oluşturulabiliyor. Migration ile eklenebilir.

### B6. Login'de rate limiting / brute-force koruması yok
Art arda yanlış şifre denemesini sınırlayan hiçbir mekanizma yok.

### B7. Hiçbir admin işlemi için audit log (kim, ne zaman, ne yaptı) tutulmuyor
Bir kullanıcı silindiğinde, bir aidat kaydı silindiğinde, şifre sıfırlandığında — bunların hiçbiri loglanmıyor. Küçük ölçekte kritik değil ama "kim bu aidatı sildi" sorusu bir gün sorulabilir.

### B8. JWT önceden iptal edilemiyor
Token süresi (24 saat) dolmadan bir kullanıcının oturumunu zorla kapatamıyoruz (bilinen, kabul edilmiş bir tradeoff — bkz. [02-auth-kullanici.md](02-auth-kullanici.md)).

### B9. Loglama stratejisi hâlâ karar bekliyor
Gin'in varsayılan logger'ı mı yeterli, yapılandırılmış (structured, ör. `slog`) log mı istiyoruz — Modül 01'den beri açık.

---

## C. Frontend'de eksikler

### C1. Arama (search) hiçbir listede yok
Kullanıcı, daire, talep listelerinde metne göre arama/filtreleme yapılamıyor.

### C2. Kendi profil bilgilerini görüntüleme sayfası yok
Sadece "şifre değiştir" var. E-posta/telefon gibi ek bilgi alanları da yok (şu an şemada da yok, ileride WhatsApp entegrasyonu için telefon numarası gerekecek — bkz. A1).

### C3. Responsive/mobil tasarım hiç doğrulanmadı
Kenar çubuğu (sidebar) düzeni sadece 1400px genişlikte test edildi. Dar ekranda (telefon) sidebar'ın nasıl davranacağı (muhtemelen taşacak/kırılacak) bilinmiyor.

### C4. Frontend bundle boyutu uyarısı çözülmedi
`vite build` her seferinde "chunk 900KB'tan büyük" uyarısı veriyor (PrimeVue'nun tamamı tek pakette). Düşük öncelik — bina ölçeğinde kullanıcı sayısı azken sayfa yükleme hızı sorun yaratmıyor, ama code-splitting (`dynamic import()`) ile çözülebilir.

### C5. Koyu tema (dark mode) hazırlığı var ama hiç kullanılmıyor
`main.js`'te `darkModeSelector: '.app-dark'` tanımlı ama bu class'ı hiçbir yerde eklemiyoruz — yani koyu tema şu an ölü kod, ya tamamlanmalı ya da kaldırılmalı.

---

## D. Kalite ve güvenilirlik

### D1. Sıfır otomatik test
Ne Go tarafında (`go test`) ne frontend tarafında hiç test dosyası yok. Bu oturumda her şeyi Playwright ile **manuel/tek seferlik** doğruladık — kalıcı, tekrar çalıştırılabilir bir test suite'i yok.

Önerilen kapsam (kullanıcı önceki tartışmada "sadece kritik iş mantığı" demişti, kapsamlı suite değil):
- `internal/auth`: `HashPassword`/`CheckPassword` round-trip, `GenerateToken`/`ParseToken` (geçerli + süresi dolmuş + bozuk token)
- `internal/services/auth_service.go`: user enumeration koruması (yanlış şifre vs. olmayan kullanıcı → aynı hata)
- `internal/services/talep_service.go`: `gizleGerekiyorsaTemizle` anonimlik mantığı (private fonksiyon, aynı paketten test edilebilir, DB gerekmez)
- **Mimari engel:** `AidatService`/`AuthService` gibi servisleri mock repository ile test edebilmek için, repository'lerin bazılarının **interface**e çevrilmesi gerekecek (şu an somut struct'lar, `*repository.KullaniciRepository` gibi) — küçük ama gerçek bir refactor.

### D2. CI/CD pipeline yok
Kod push edildiğinde otomatik build/test çalıştıran hiçbir GitHub Actions (veya benzeri) iş akışı yok.

---

## E. Production'a alma (bilinçli olarak kapsam dışı — sadece referans için)

Kullanıcı bu projeyi **şimdilik yerel/öğrenme amaçlı** tutmaya karar verdi (2026-07-02). Aşağıdakiler gerçek bir apartmanda kullanılacaksa gerekecek ama şu an aktif plana dahil değil:

- Deployment (nerede barınacak — VPS/cloud, domain, ters proxy)
- HTTPS/TLS sertifikası
- Production'da secret yönetimi (`.env` yerine gerçek bir secrets manager)
- Veritabanı yedekleme stratejisi
- `FRONTEND_ORIGIN`/CORS ayarlarının production domain'ine göre güncellenmesi

---

## Öncelik önerisi (istenirse sırasıyla ele alınabilir)

| Sıra | Madde | Neden bu sırada |
|---|---|---|
| 1 | B2 — Aidat/Talep filtre UI'ı | Backend zaten hazır, sadece frontend işi, hızlı kazanım |
| 2 | B5 — `daire_no` unique constraint | Tek satır migration, veri bütünlüğü riski kapatır |
| 3 | B3, B4 — Talep silme + Duyuru düzenleme | Küçük, izole, mevcut kalıpları tekrarlıyor |
| 4 | D1 — Kritik testler | Bundan sonra yapılacak her değişiklikte güven ağı sağlar |
| 5 | B1 — Sunucu taraflı sayfalama | Veri büyüdükçe önemi artacak, şimdi acil değil |
| 6 | B6 — Rate limiting | Güvenlik sertleştirme, gerçek kullanım öncesi önemli |
| 7 | A1/A2 — WhatsApp + Ödeme Eşleştirme | En büyük, en karmaşık iş — Meta kurulumu paralelde başlatılabilir |
| — | C3, C4, C5, B7, B8, B9, D2, Kategori E | Düşük öncelik / bilinçli olarak ertelenen, ihtiyaç çıktıkça ele alınır |

Bu sıralama bir öneri — hangisinden başlamak istediğine sen karar ver.
