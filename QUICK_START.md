# 🚀 Quick Start Guide - WhatsApp Gateway Multi Device

Panduan singkat untuk menjalankan WhatsApp Gateway dengan multiple devices dalam 5 menit!

---

## 📋 Prerequisites

- **Go** >= 1.20
- **GCC/SQLite** (untuk compile CGO)
- **Nomor WhatsApp** yang akan digunakan

---

## ⚡ Quick Installation

### Windows (MSYS2 MinGW64)

```bash
# 1. Clone project
git clone <your-repo>
cd go-whatsapp-gateway

# 2. Install dependencies
go mod tidy

# 3. Build
export CGO_ENABLED=1
export CC=x86_64-w64-mingw32-gcc
go build -o wa-gateway.exe

# 4. Create .env file
echo "PORT=3000" > .env
echo "API_TOKEN=your-secret-token-here" >> .env

# 5. Run
./wa-gateway.exe
```

### Linux/Mac

```bash
# 1. Clone project
git clone <your-repo>
cd go-whatsapp-gateway

# 2. Install dependencies
go mod tidy

# 3. Build
export CGO_ENABLED=1
go build -o wa-gateway

# 4. Create .env file
cat > .env << EOF
PORT=3000
API_TOKEN=your-secret-token-here
EOF

# 5. Run
./wa-gateway
```

---

## 🎯 First Steps - Connect Your First Device

### 1. Start the Server

```bash
./wa-gateway
# Output: [SERVER] running on :3000
```

### 2. Create Device (Recommended - Auto-Generated ID)

```bash
curl -X POST http://localhost:3000/device/create \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My First Device",
    "phone_number": "08123456789"
  }'
```

**Response:**

```json
{
  "success": true,
  "device_id": "my-first-device-1734567890-a1b2c3d4",
  "name": "My First Device",
  "message": "Device created successfully. Please scan QR code to activate."
}
```

**Alternative: Connect Device with Custom ID**

```bash
curl -X POST http://localhost:3000/device/connect \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{"device_id":"my-custom-device"}'
```

**Response:**

```json
{
  "success": true,
  "device_id": "my-custom-device",
  "message": "Device connected. Please scan QR code if needed."
}
```

### 3. Get QR Code

Buka di browser (gunakan device_id yang didapat dari step 2):

```
http://localhost:3000/device/qr?device_id=my-first-device-1734567890-a1b2c3d4&token=your-secret-token-here
```

**Atau via token di header:**

```
http://localhost:3000/device/qr?device_id=my-first-device-1734567890-a1b2c3d4
Authorization: Bearer your-secret-token-here
```

### 4. Scan QR Code

1. Buka WhatsApp di HP
2. Tap **Menu (⋮)** → **Linked Devices**
3. Tap **Link a Device**
4. Scan QR code dari browser

### 5. Check Status

```bash
curl http://localhost:3000/device/status?device_id=my-first-device-1734567890-a1b2c3d4 \
  -H "Authorization: Bearer your-secret-token-here"
```

**Response jika sudah terkoneksi:**

```json
{
  "success": true,
  "device_id": "my-first-device-1734567890-a1b2c3d4",
  "name": "My First Device",
  "is_ready": true,
  "has_qr": false,
  "phone_number": "628123456789"
}
```

### 6. Send Your First Message! 🎉

```bash
curl -X POST http://localhost:3000/device/send-message \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "my-first-device-1734567890-a1b2c3d4",
    "number": "08123456789",
    "message": "Hello! This is my first message from WhatsApp Gateway!"
  }'
```

**Response:**

```json
{
  "success": true,
  "device_id": "my-first-device-1734567890-a1b2c3d4",
  "id": "3EB0XXXXXXXXXXXXX"
}
```

---

## 🔥 Quick Commands Cheat Sheet

### List All Devices

```bash
curl http://localhost:3000/devices \
  -H "Authorization: Bearer your-secret-token-here"
```

### Create New Device (Auto-Generated ID)

```bash
curl -X POST http://localhost:3000/device/create \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Sales Bot",
    "phone_number": "08123456789"
  }'
```

### Connect New Device (Custom ID)

```bash
curl -X POST http://localhost:3000/device/connect \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{"device_id":"sales-bot"}'
```

### Check Device Status

```bash
curl http://localhost:3000/device/status?device_id=sales-bot \
  -H "Authorization: Bearer your-secret-token-here"
```

### Send Message

```bash
curl -X POST http://localhost:3000/device/send-message \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "sales-bot",
    "number": "628123456789",
    "message": "Test message"
  }'
```

### Logout Device

```bash
curl -X POST http://localhost:3000/device/logout?device_id=sales-bot \
  -H "Authorization: Bearer your-secret-token-here"
```

---

## 💡 Pro Tips

### 1. Device Naming

**Using Create Device (Recommended):**
Device ID auto-generated dari nama, contoh:

- Name: `Customer Service Team` → ID: `customer-service-team-1734567890-a1b2c3d4`
- Name: `Marketing Bot` → ID: `marketing-bot-1734567890-b2c3d4e5`
- Name: `Sales Department` → ID: `sales-department-1734567890-c3d4e5f6`

**Using Connect Device (Custom ID):**
Gunakan nama yang deskriptif:

```
✅ customer-service-team
✅ marketing-bot
✅ sales-department
✅ support-shift-1

❌ device1
❌ abc
❌ test
```

### 2. Authorization Header

Bisa via query parameter:

```
?token=your-secret-token-here
```

Atau via header (recommended):

```
Authorization: Bearer your-secret-token-here
```

### 3. Number Format

Format Indonesia:

```json
"number": "08123456789"    // ✅ OK
"number": "628123456789"   // ✅ OK
"number": "+628123456789"  // ❌ No
```

### 4. Check Logs

```bash
# Lihat real-time logs
tail -f logs.txt

# Filter per device
grep "my-first-device" logs.txt
```

---

## 🐛 Troubleshooting

### QR Code tidak muncul?

1. Tunggu beberapa detik
2. Refresh browser
3. Check status apakah device sudah pernah login sebelumnya

### Device sudah scan QR tapi `is_ready` masih false?

1. Tunggu 5-10 detik untuk sinkronisasi
2. Check log untuk message "connected"
3. Coba check status lagi

### Send message gagal dengan error "not ready"?

1. Check status device dengan endpoint `/device/status`
2. Pastikan `is_ready = true`
3. Pastikan HP yang di-link masih online

### Build error "gcc not found"?

**Windows:**

- Install MSYS2 dan GCC via: `pacman -S mingw-w64-x86_64-gcc`
- Build via MSYS2 MinGW64 terminal

**Linux:**

```bash
sudo apt install gcc libsqlite3-dev
```

---

## 📚 Next Steps

Setelah berhasil menjalankan first device, pelajari lebih lanjut:

1. **README.md** - Dokumentasi lengkap semua fitur
2. **postman_collection.json** - Import ke Postman/Insomnia untuk testing
3. Implementasi multiple devices untuk use case Anda
4. Setup production dengan systemd/Docker

---

## 📞 Need Help?

- 📖 Baca [README.md](./README.md) untuk dokumentasi lengkap
- 🐛 Report bug via GitHub Issues
- 💬 Diskusi di GitHub Discussions

---

## 🎉 Congratulations!

Anda telah berhasil setup WhatsApp Gateway Multi Device!

Sekarang Anda bisa:

- ✅ Connect multiple WhatsApp devices
- ✅ Send messages from different devices
- ✅ Manage devices independently
- ✅ Build automation with WhatsApp API

**Happy coding!** 🚀
