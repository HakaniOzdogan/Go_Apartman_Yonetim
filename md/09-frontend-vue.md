# 09 — Frontend (Vue)

[← Master roadmap](00-ROADMAP.md)

## Amaç

Vue 3 tabanlı panelin sıfırdan kurulumu: admin paneli, sakin paneli, talep panosu, aidat görüntüleme.

## Durum

☐ Yapılacak

## Bağımlılıklar

- [01-backend-altyapi](01-backend-altyapi.md)
- [02-auth-kullanici](02-auth-kullanici.md)
- [03-daire-yonetimi](03-daire-yonetimi.md)

(Frontend'in bir şeye bağlanabilmesi için en az bu üç modülün temel API'leri hazır olmalı.)

## Yapılacaklar

- [ ] Vite ile Vue 3 projesi oluşturma
- [ ] Vue Router kurulumu (login, admin paneli, sakin paneli rotaları + role-based route guard)
- [ ] Pinia store'ları (auth, daireler, aidatlar, talepler, duyurular)
- [ ] API client katmanı (axios veya fetch wrapper, JWT token'ı header'a otomatik ekleyen interceptor)
- [ ] Component kütüphanesi kararı (PrimeVue / Tailwind / sade CSS) — henüz karar verilmedi
- [ ] Sayfalar: Login, Admin Dashboard, Sakin Dashboard, Talep Panosu, Aidat Görüntüleme, Duyurular

## Notlar / Kararlar

- Vue 3 + Vite + Pinia + Vue Router seçildi (bkz. mimari tartışması) — Vue 2/Vuex/Vue CLI kullanılmayacak.
