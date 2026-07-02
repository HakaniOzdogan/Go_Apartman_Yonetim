# 09 — Frontend (Vue)

[← Master roadmap](00-ROADMAP.md)

## Amaç

Vue 3 tabanlı panelin sıfırdan kurulumu: admin paneli, sakin paneli, talep panosu, aidat görüntüleme.

## Durum

✅ Tamamlandı — tüm temel paneller çalışıyor, gerçek tarayıcıda uçtan uca test edildi.

## Bağımlılıklar

- [01-backend-altyapi](01-backend-altyapi.md)
- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

(Frontend'in bir şeye bağlanabilmesi için en az bu üç modülün temel API'leri hazır olmalı.)

## Yapılacaklar

- [x] Vite ile Vue 3 projesi oluşturma (`frontend/`, düz JavaScript — TypeScript değil)
- [x] Vue Router kurulumu — `meta.requiresAuth` + `beforeEach` guard ile giriş kontrolü (henüz role-based, sadece auth-based)
- [x] Pinia store'u: `auth` (token/role/kullaniciId, login/logout, localStorage ile kalıcılık) — `daireler`/`aidatlar`/`talepler`/`duyurular` store'ları henüz yok
- [x] API client katmanı (`src/api/client.js`, axios + JWT'yi otomatik ekleyen interceptor)
- [x] Backend'e CORS desteği eklendi (`gin-contrib/cors`, `.env`'deki `FRONTEND_ORIGIN`) — frontend olmadan bu ihtiyaç fark edilmeyecekti
- [x] Login sayfası (`LoginView.vue`) + Dashboard (son duyurular) — **gerçek tarayıcıda (Playwright ile) uçtan uca test edildi**: giriş, JWT, rol görüntüleme, sayfa yenilemede oturumun korunması, konsol hatası yok
- [x] Component kütüphanesi kararı: **PrimeVue** (`@primeuix/themes` — deprecated `@primevue/themes` değil) — tablo/form ağırlıklı admin paneli için DataTable/Dialog/Tag hazır gelmesi büyük zaman kazandırdı
- [x] Gerçek sayfalar: `DaireYonetimiView` (admin, tam CRUD), `AidatlarView` (rol bazlı görünüm + oluşturma/toplu oluşturma/ödeme işaretleme), `TaleplerView` + `TalepDetayView` (oluşturma, yorum, admin durum değiştirme, anonimlik), `DuyurularView` (admin oluşturma/silme, herkes okuma)
- [x] `App.vue`'da rol bazlı navigasyon (admin `Daireler` linkini görüyor, sakin görmüyor) + `Toast`/`ConfirmDialog` global bileşenleri

## Notlar / Kararlar

- Vue 3 + Vite + Pinia + Vue Router seçildi (bkz. mimari tartışması) — Vue 2/Vuex/Vue CLI kullanılmayacak.
- **2026-07-02 karar:** WhatsApp modülü (07) ertelendi, sıra bu modüle (Frontend) verildi — önce çalışan bir giriş ekranı/panel istendi.
- **Bulunan ve düzeltilen bir CSS hatası:** Vite'ın scaffold ettiği `style.css`'te kök seviyede `line-height: 145%` (yüzde) tanımlıydı. Yüzde `line-height`, hesaplanıp **sabit bir piksel değeri olarak** miras alınıyor — küçük font-size'da hesaplanan bu sabit değer, büyük bir başlığa (`h1`, 56px) miras kalınca satırların üst üste binmesine yol açtı. Çözüm: `line-height`'ı birimsiz sayı (`1.5`) olarak vermek — bu her elemanın kendi font-size'ına göre yeniden hesaplanarak miras alınıyor. Ayrıca Vite'ın demo ana sayfasına özel ölü CSS (`.hero`, `#next-steps`, `#docs`, `.ticks` vb.) temizlendi.
- `Aidat.Tutar` (`decimal.Decimal`) JSON'da **string** olarak geliyor (örn. `"750"`) — sayfalar yazılırken matematik işlemi gerekiyorsa parse edilmesi gerektiği unutulmamalı (bkz. [04-aidat-sistemi](04-aidat-sistemi.md)).
- **2026-07-02 görsel yenileme:** Kullanıcı arayüzün "çok kötü" olduğunu belirtti. Stitch/21st.dev MCP entegrasyonları (oturum yeniden başlatma / API anahtarı gerektirdiği için) hemen kullanılamadığından, arayüz doğrudan elle yenilendi: `main.js`'te özel PrimeVue teması (`definePreset` ile indigo ana renk), `App.vue`'da üst bar yerine ikonlu kenar çubuğu (sidebar) navigasyonu, tüm sayfalarda `Card` ile sarmalanmış tablolar + `stripedRows` + `paginator`, tutarlı `page-header` (başlık+alt yazı+aksiyon butonu) düzeni, boş durum (empty state) ikonları, Login sayfası düz HTML'den PrimeVue bileşenlerine taşındı. `AidatRepository.FindAll`'a `Preload("Daire")` eklenerek ham ID yerine okunur "Daire No" gösterimi sağlandı. Tüm sayfalar Playwright ile görsel olarak doğrulandı, konsol hatası yok.
- Stitch MCP (`https://stitch.googleapis.com/mcp`, HTTP transport, proje-özel `local` scope) yapılandırıldı ama Claude Code'un mevcut oturumu yeniden başlatılana kadar kullanılamıyor — ileride tasarım üretimi için kullanılabilir.
- **PrimeVue `InputNumber` tuzağı:** `id="..."` prop'u gerçek `<input>`'a değil dıştaki sarmalayıcı `<span>`'e gidiyor — `<label for="...">` ile eşleştirmek ve otomasyon testlerinin input'u bulabilmesi için `inputId="..."` kullanılmalı.
- **Gerçek tarayıcıda test ederken bulunan ve düzeltilen bir mantık hatası:** Talep listesinde/detayında gönderen ismi `isimGizli` bayrağına bakılarak gösteriliyordu (`isimGizli ? 'Anonim' : ...`) — bu, admin için bile her zaman "Anonim" gösteriyordu, çünkü bayrak `true` kaldığı sürece frontend kendi kararını veriyordu. Doğrusu: backend zaten `olusturanKullanici` alanını (admin görebiliyorsa) gönderiyor ya da hiç göndermiyor — frontend `talep.olusturanKullanici ? ... : 'Anonim'` şeklinde **backend'in gönderip göndermediğine** güvenmeli, `isimGizli`'yi kendi başına yorumlamamalı. Bu, Playwright ile admin/sakin/farklı-sakin senaryolarını gerçekten sürmeden fark edilmeyecek bir hataydı.
- Tüm paneller Playwright ile uçtan uca test edildi: daire/aidat/duyuru CRUD, talep oluşturma + anonimlik (admin görüyor, farklı daireden sakin görmüyor) + yorum + durum değiştirme, rol bazlı navigasyon/buton görünürlüğü. Test verisi (kullanıcılar, geçici daire/aidat/duyuru/talep) temizlendi.
