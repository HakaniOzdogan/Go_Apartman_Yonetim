# 07 — WhatsApp Entegrasyonu

[← Master roadmap](00-ROADMAP.md)

## Amaç

Resmi Meta WhatsApp Business Cloud API üzerinden gelen mesaj/dekont okuma ve giden bildirim/hatırlatma gönderme.

## Durum

☐ Yapılacak — **kurulum kısmı kod tarafından bağımsız, şimdiden başlatılabilir/başlatılmalı.**

## Bağımlılıklar

- [04-aidat-sistemi](04-aidat-sistemi.md)
- [05-talep-sistemi](05-talep-sistemi.md)

## Yapılacaklar

### Kod dışı kurulum (erken başlatılmalı, günler sürebilir)
- [ ] Meta Developer hesabı + Business Manager doğrulaması
- [ ] Ayrı, doğrulanmış WhatsApp işletme numarası kaydı
- [ ] İlk template mesajların (aidat hatırlatma vb.) Meta onayına gönderilmesi

### Kod tarafı
- [ ] Webhook endpoint'i (`POST /webhooks/whatsapp`) — Meta'nın doğrulama handshake'i (GET ile `hub.challenge`) dahil
- [ ] Gelen mesaj/medya (dekont fotoğrafı) işleme ve `whatsapp_mesajlari` log tablosuna yazma (migration gerekecek)
- [ ] Giden mesaj client'ı (Graph API `POST /messages`)
- [ ] Template mesaj gönderme fonksiyonu (24 saat penceresi dışı için)
- [ ] Serbest metin gönderme fonksiyonu (24 saat penceresi içi için)
- [ ] Gelen talep mesajlarının [05-talep-sistemi](05-talep-sistemi.md)'ndeki `Talep` kaydına dönüştürülmesi

## Notlar / Kararlar

- Resmi API seçildi (whatsmeow gibi resmi olmayan kütüphaneler değil) — ban riski yok ama mevcut kişisel numara kullanılamıyor, ayrı doğrulanmış numara şart (bkz. mimari tartışması).
- 24 saatlik mesajlaşma penceresi kuralı: sakin son mesajından itibaren 24 saat içinde serbest metin gönderilebilir, dışında sadece onaylı template.
