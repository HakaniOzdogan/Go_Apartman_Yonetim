# 08 — Ödeme/Dekont Eşleştirme

[← Master roadmap](00-ROADMAP.md)

## Amaç

WhatsApp üzerinden admin'e gelen dekont fotoğraflarının ilgili sakinin açık aidatına otomatik eşleştirilmesi; eşleşmeyenlerin admin tarafından elle işlenebilmesi. Projenin en karmaşık iş mantığı burada.

## Durum

☐ Yapılacak

## Bağımlılıklar

- [04-aidat-sistemi](04-aidat-sistemi.md)
- [07-whatsapp-entegrasyonu](07-whatsapp-entegrasyonu.md)

## Yapılacaklar

- [ ] Eşleştirme kuralı tasarımı: gelen mesajın telefon numarası → `kullanicilar` → `daire_id` → o daireye ait açık (`odendi_mi = false`) aidat kaydı
- [ ] Tutar eşleşmesi mantığı (dekonttaki tutar ile aidat tutarı aynı mı — dekonttan tutarı nasıl okuyacağız: OCR mi, admin'in mesaja yazdığı açıklama mı?)
- [ ] Eşleşmeyen/açıklaması olmayan dekontlar için admin'e gösterilecek bir "bekleyen dekontlar" listesi
- [ ] Admin'in elle bir dekontu belirli bir aidata bağlayabildiği endpoint
- [ ] Dekont görsellerinin saklanma stratejisi — DB'de mi (bytea), dosya sisteminde mi, yoksa harici depolamada mı? Karar bekliyor.

## Notlar / Kararlar

- Bu, kullanıcının başta tarif ettiği en özgün özellik: "yöneticinin whatsapp hesabına bağlı gelen dekontlardan kişinin profilinden otomatik düşebilir, açıklaması yazılmamış dekontlar için elle düşürülebilir" (bkz. proje kapsamı tartışması).
- OCR kullanılıp kullanılmayacağı henüz karara bağlanmadı — basit versiyon: admin dekontu WhatsApp'a gönderirken mesaja daire no yazar, sistem bunu okur. Gelişmiş versiyon: dekont görselinden OCR ile tutar/tarih çıkarma. İlk aşamada basit versiyonla başlanması önerilir.
