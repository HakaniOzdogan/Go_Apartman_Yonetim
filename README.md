# Apartman Yönetim Sistemi — Katmanlı Mimaride Go + Vue Uygulaması

> Daire, aidat, arıza/istek talepleri, duyurular ve kullanıcıları tek panelden yöneten; yönetici ve sakin rollerine göre farklı yetkiler sunan, handler → service → repository katmanlarıyla yazılmış bir apartman yönetim uygulaması.

---

## Hangi sorunu çözüyor?

Küçük apartmanlarda aidat takibi genellikle bir defterde ya da Excel dosyasında, arıza bildirimleri ise WhatsApp gruplarında kaybolup gider. Yönetici kimin ödediğini, hangi talebin hâlâ açık olduğunu tek yerden göremez; sakin de kendi borcunu öğrenmek için yöneticiye sormak zorunda kalır.

Bu uygulama bu bilgileri tek bir veritabanında toplar ve her kullanıcıya yalnızca görmesi gerekeni gösterir:

```
Yönetici: Daire ekle → Sakin hesabı aç → Dönemlik aidatı tüm dairelere toplu oluştur → Ödendi işaretle
Sakin:    Giriş yap → Kendi aidatlarını gör → Talep aç (istersen isimsiz) → Yorumla takip et
```

## Öne çıkan özellikler

| | Özellik | Ne işe yarar? |
|---|---|---|
| 🔐 | **JWT ile giriş ve rol tabanlı yetki** | `bcrypt` ile saklanan şifreler, 24 saat geçerli HS256 token; `yonetici` ve `sakin` rolleri `RequireRole` middleware'i ile ayrılır. |
| 🏢 | **Daire yönetimi** | Daire no, kat ve metrekare bilgileriyle daire ekleme, güncelleme ve silme (yalnızca yönetici). |
| 💰 | **Aidat takibi** | Daire ve dönem (ay/yıl) bazında aidat; tutarlar `decimal` ile tutulur. Aynı daireye aynı dönem için ikinci kayıt veritabanı `UNIQUE` kısıtıyla engellenir. |
| 📦 | **Toplu aidat oluşturma** | `POST /aidatlar/topluca` ile tek istekte tüm dairelere aynı dönem ve tutarda aidat açılır. |
| 👁️ | **Rol bazlı görünürlük** | Sakin yalnızca kendi dairesinin aidatlarını görür; yönetici `daireId`, `donemAy`, `donemYil`, `odendiMi` filtrelerini kullanabilir. |
| 🛠️ | **Talep sistemi** | Sakinler talep açar, durum `acik → islemde → kapali` olarak yönetici tarafından güncellenir; talep altına yorum yazılabilir. |
| 🕶️ | **İsimsiz talep** | `isim_gizli` işaretli taleplerde talep sahibinin kimliği yönetici dışındaki kullanıcılara dönen cevaptan çıkarılır. |
| 📢 | **Duyurular** | Yönetici duyuru yayınlar/siler; son duyurular giriş sonrası panelde kart olarak listelenir. |
| 👥 | **Kullanıcı yönetimi** | Yönetici kullanıcı oluşturur, günceller, siler ve şifre sıfırlar; her kullanıcı kendi şifresini değiştirebilir. |

## Mimari

```mermaid
flowchart TB
    subgraph FE["Frontend — Vue 3 + PrimeVue"]
        V["views/<br/>Login · Dashboard · Daireler · Aidatlar<br/>Talepler · TalepDetay · Duyurular · Kullanıcılar"]
        ST["stores/auth.js (Pinia)<br/>token + rol"]
        RT["router — requiresAuth / requiresRole guard"]
        AC["api/client.js (axios)<br/>Authorization: Bearer"]
        V --> AC
        RT --> ST
        AC --> ST
    end

    subgraph BE["Backend — Go + Gin (cmd/api)"]
        MW["middleware/<br/>AuthRequired · RequireRole"]
        H["handlers/<br/>istek doğrulama (binding) + JSON cevap"]
        S["services/<br/>iş kuralları, rol bazlı görünürlük"]
        R["repository/<br/>GORM sorguları"]
        M["models/"]
        A["auth/<br/>JWT + bcrypt"]
        MW --> H --> S --> R
        R --> M
        S --> A
        MW --> A
    end

    AC -- "HTTP :8080" --> MW
    R --> DB[("PostgreSQL<br/>daireler · kullanicilar · aidatlar<br/>talepler · talep_yorumlari · duyurular")]
```

Bağımlılıklar `cmd/api/main.go` içinde elle kurulur (repository → service → handler); global durum yoktur, her katman bir alttakini constructor ile alır.

## Teknoloji yığını

| Katman | Teknoloji |
|---|---|
| Backend | Go, Gin, `gin-contrib/cors` |
| Veritabanı | PostgreSQL, GORM (`gorm.io/driver/postgres`, pgx) |
| Kimlik doğrulama | `golang-jwt/jwt/v5` (HS256), `golang.org/x/crypto/bcrypt` |
| Para birimi | `shopspring/decimal` |
| Yapılandırma | `joho/godotenv` |
| Frontend | Vue 3, Vue Router, Pinia, PrimeVue 4 (Aura teması), PrimeIcons, Vite |
| HTTP istemcisi | axios |

## Kurulum ve çalıştırma

Gereksinimler: Go (go.mod: `go 1.26`) · PostgreSQL · Node.js · npm

### 1. Veritabanı

```bash
createdb apartman_yonetim_db
psql -d apartman_yonetim_db -f migrations/0001_init_schema.sql
psql -d apartman_yonetim_db -f migrations/0002_talep_anonimlik.sql
psql -d apartman_yonetim_db -f migrations/0003_duyurular.sql
```

> `0001_init_schema.sql` bir PostgreSQL 18 `pg_dump` çıktısıdır ve `\restrict` meta komutlarını içerir; daha eski bir `psql` ile çalıştırırken bu iki satır hata verirse silinebilir.

### 2. Ortam değişkenleri

```bash
cp .env.example .env
```

| Değişken | Açıklama |
|---|---|
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | PostgreSQL bağlantısı |
| `JWT_SECRET` | Token imzalama anahtarı — uzun ve rastgele bir değer girin |
| `GIN_MODE` | `debug` / `release` (varsayılan `debug`) |
| `FRONTEND_ORIGIN` | CORS için izin verilen adres (varsayılan `http://localhost:5173`) |

### 3. İlk yönetici hesabı

Kayıt ekranı yoktur; ilk yönetici veritabanına elle eklenir. Şifre hash'i için projedeki küçük yardımcı araç kullanılır:

```bash
go run ./cmd/hashgen <sifre>
```

```sql
INSERT INTO kullanicilar (ad_soyad, username, password_hash, role)
VALUES ('Site Yöneticisi', 'yonetici', '<hashgen çıktısı>', 'yonetici');
```

Sonraki kullanıcılar arayüzdeki **Kullanıcı Yönetimi** sayfasından oluşturulabilir.

### 4. Backend

```bash
go run ./cmd/api          # http://localhost:8080
curl http://localhost:8080/health
```

### 5. Frontend

```bash
cd frontend
npm install
npm run dev               # http://localhost:5173
```

Frontend, API adresini `frontend/src/api/client.js` içinde `http://localhost:8080` olarak kullanır.

## API uç noktaları

🔓 herkese açık · 🔑 giriş gerekli · 👑 yalnızca `yonetici`

| Metot | Yol | Yetki | Açıklama |
|---|---|---|---|
| `GET` | `/health` | 🔓 | Sağlık kontrolü |
| `POST` | `/login` | 🔓 | Kullanıcı adı + şifre → JWT |
| `GET` | `/me` | 🔑 | Oturumdaki kullanıcı |
| `PATCH` | `/me/sifre` | 🔑 | Kendi şifresini değiştirme |
| `GET` | `/daireler`, `/daireler/:id` | 🔓 | Daire listesi / detay |
| `POST` `PATCH` `DELETE` | `/daireler[/:id]` | 👑 | Daire ekle / güncelle / sil |
| `GET` | `/aidatlar` | 🔑 | Aidatlar (sakin: yalnızca kendi dairesi; filtreler: `daireId`, `donemAy`, `donemYil`, `odendiMi`) |
| `POST` | `/aidatlar` | 👑 | Tek daireye aidat |
| `POST` | `/aidatlar/topluca` | 👑 | Tüm dairelere aidat |
| `PATCH` | `/aidatlar/:id` | 👑 | Ödeme durumunu değiştir (ödeme tarihi otomatik) |
| `DELETE` | `/aidatlar/:id` | 👑 | Aidat sil |
| `GET` | `/talepler`, `/talepler/:id` | 🔑 | Talepler / detay |
| `POST` | `/talepler` | 🔑 | Talep oluştur (`isimGizli` destekli) |
| `POST` | `/talepler/:id/yorumlar` | 🔑 | Talebe yorum |
| `PATCH` | `/talepler/:id` | 👑 | Talep durumu (`acik`, `islemde`, `kapali`) |
| `GET` | `/duyurular` | 🔓 | Duyurular |
| `POST` `DELETE` | `/duyurular[/:id]` | 👑 | Duyuru yayınla / sil |
| `GET` `POST` `PATCH` `DELETE` | `/kullanicilar[/:id]` | 👑 | Kullanıcı yönetimi |
| `PATCH` | `/kullanicilar/:id/sifre-sifirla` | 👑 | Yönetici tarafından şifre sıfırlama |

## Proje yapısı

```
Go_Apartman_Yonetim/
├── cmd/
│   ├── api/main.go           # bağımlılık kurulumu, Gin router, CORS, rotalar
│   └── hashgen/main.go       # bcrypt hash üreten küçük CLI
├── internal/
│   ├── config/               # .env okuma, DSN
│   ├── database/             # GORM bağlantısı
│   ├── auth/                 # JWT üretme/doğrulama, bcrypt
│   ├── middleware/           # AuthRequired, RequireRole
│   ├── handlers/             # HTTP katmanı (Gin binding ile doğrulama)
│   ├── services/             # iş kuralları
│   ├── repository/           # veri erişimi (GORM)
│   └── models/               # Daire, Kullanici, Aidat, Talep, TalepYorumu, Duyuru
├── migrations/               # SQL şema dosyaları (0001–0003)
├── frontend/                 # Vue 3 + PrimeVue arayüzü
│   └── src/{views,stores,router,api}
└── md/                       # modül bazlı yol haritası ve teknik borç envanteri
```

## Tasarım kararları

- **Katmanlı mimari:** Handler yalnızca HTTP ile, service iş kurallarıyla, repository yalnızca veritabanıyla ilgilenir. Örneğin "sakin sadece kendi aidatını görür" kuralı handler'da değil `AidatService.GetAidatlarForUser` içinde uygulanır.
- **Kuralı veritabanına da yazmak:** Aidat tekilliği hem `UNIQUE (daire_id, donem_ay, donem_yil)` kısıtıyla korunur hem de servis PostgreSQL `23505` hata kodunu yakalayıp anlaşılır bir hata mesajına çevirir.
- **Gizliliği sunucuda uygulamak:** İsimsiz talepte talep sahibinin bilgisi frontend'de gizlenmez, API cevabından hiç gönderilmez.
- **Şema SQL dosyalarıyla yönetiliyor:** GORM `AutoMigrate` kullanılmıyor; şema değişiklikleri numaralı migration dosyalarıyla ilerliyor.

## Yol haritası

Modül durumları [`md/00-ROADMAP.md`](md/00-ROADMAP.md), bilinen eksikler (sunucu taraflı sayfalama, otomatik testler, login rate limiting vb.) [`md/10-eksikler-ve-teknik-borc.md`](md/10-eksikler-ve-teknik-borc.md) dosyasında listelenir. WhatsApp entegrasyonu ve dekont eşleştirme modülleri planlanmış, ertelenmiştir.

---

Bu proje, Arjeta'daki Go stajı (Temmuz 2026) kapsamında geliştirilmiştir.
