# PassGenV01

Güvenli şifre oluşturucu - Norton benzeri modern UI ile.

## Özellikler

- 🔐 Kriptografik güvenli rastgele şifre üretimi (crypto/rand)
- 📏 Ayarlanabilir şifre uzunluğu (4-128 karakter)
- 🔢 Sayı (0-9) dahil etme/kaldırma
- 🎯 Sembol desteği: `! #$ % & @ ? *`
- 🔤 Büyük/küçük harf karışımı (Mixed Case)
- 📊 Şifre güçlülük göstergesi (Weak/Fair/Good/Strong)
- 📋 Tek tıkla kopyalama
- 🎨 Renkli karakter gösterimi (sayılar mavi, semboller turkuaz, büyük harfler mor)
- 🐳 Docker desteği

## Hızlı Başlangıç

```bash
# Docker ile çalıştır
docker compose up -d

# Erişim
http://localhost:5482
```

## API

```
POST /api/generate
Content-Type: application/json

{
  "length": 12,
  "numbers": true,
  "symbols": true,
  "mixedCase": true
}

Response:
{
  "password": "d2Z!Thir$6LK",
  "strength": "Strong",
  "score": 100
}
```

## Tech Stack

- **Backend:** Go (crypto/rand ile güvenli random)
- **Frontend:** Vanilla HTML/CSS/JS
- **Container:** Docker + Alpine Linux