# 📱 Go WhatsApp Gateway (WhatsMeow)

WhatsApp Gateway berbasis **Go + WhatsMeow** menggunakan **WhatsApp Web protocol** (bukan WhatsApp Business API).

## ✨ Fitur
- Login via **QR Code**
- Kirim pesan teks
- REST API dengan **Bearer Token**
- Session tersimpan (SQLite)
- Bisa dijalankan di **Windows (local dev)** & **Linux (Ubuntu server)**

---

## ⚠️ Catatan Penting
- Ini **BUKAN WhatsApp Business API**
- Menggunakan WhatsApp Web (reverse-engineered)
- Risiko logout sewaktu-waktu dari WhatsApp adalah **normal**

---

## 📦 Requirement Umum
- Go **>= 1.20**
- SQLite
- Internet stabil
- Nomor WhatsApp aktif (HP harus online)

---

## 🪟 Instalasi & Menjalankan di Windows (Local Development)

### 1️⃣ Install Go
Download dari:
```
https://go.dev/dl/
```

Pastikan:
```bat
go version
```

---

### 2️⃣ Install MSYS2 & GCC (WAJIB)
Download:
```
https://www.msys2.org/
```

Install toolchain:
```bash
pacman -S --needed base-devel mingw-w64-x86_64-toolchain
```

Pastikan:
```bash
gcc --version
```

---

### 3️⃣ Pastikan Go Terbaca di MSYS2
Edit file:
```bash
nano ~/.bashrc
```

Tambahkan:
```bash
export PATH="$PATH:/c/Program Files/Go/bin"
```

Restart **MSYS2 MinGW64**, lalu cek:
```bash
go version
```

---

### 4️⃣ Clone Project & Install Dependency
```bash
cd /c/Users/USERNAME/Desktop
git clone <repo-ini>
cd go-wa-gateway
go mod tidy
```

---

### 5️⃣ Buat File `.env`
```env
PORT=3000
API_TOKEN=super-secret-token
```

---

### 6️⃣ Build (WAJIB via MSYS2 MinGW64)
```bash
export CGO_ENABLED=1
export CC=x86_64-w64-mingw32-gcc
export CXX=x86_64-w64-mingw32-g++

go clean -cache
go build -o wa-gateway.exe
```

---

### 7️⃣ Jalankan
```bash
./wa-gateway.exe
```

Output normal:
```
[SERVER] Running on :3000
[QR] QR code received
```

---

### 8️⃣ Scan QR
Buka browser:
```
http://localhost:3000/qr?token=super-secret-token
```

Scan via WhatsApp → status `connected`

---

## 🐧 Instalasi & Menjalankan di Linux (Ubuntu 20.04)

### 1️⃣ Install Dependency
```bash
sudo apt update
sudo apt install -y git gcc sqlite3 libsqlite3-dev
```

---

### 2️⃣ Install Go
```bash
wget https://go.dev/dl/go1.24.2.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.2.linux-amd64.tar.gz
```

Tambahkan ke PATH:
```bash
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

Cek:
```bash
go version
```

---

### 3️⃣ Clone Project
```bash
git clone <repo-ini>
cd go-wa-gateway
go mod tidy
```

---

### 4️⃣ Buat `.env`
```env
PORT=3000
API_TOKEN=super-secret-token
```

---

### 5️⃣ Build
```bash
export CGO_ENABLED=1
go build -o wa-gateway
```

---

### 6️⃣ Jalankan
```bash
./wa-gateway
```

---

## 🔐 API Endpoint

### Health Check
```http
GET /
```

Response:
```json
{
  "status": "running",
  "whatsapp": "connected"
}
```

---

### QR Code
```http
GET /qr
Authorization: Bearer API_TOKEN
```

---

### Send Message
```http
POST /send-message
Authorization: Bearer API_TOKEN
Content-Type: application/json
```

Body:
```json
{
  "number": "08123456789",
  "message": "Halo dari Go WhatsApp Gateway"
}
```

---

### Logout & Reset Session
```http
POST /logout
Authorization: Bearer API_TOKEN
```

---

## 📁 File Penting
| File | Fungsi |
|----|----|
| session.db | Session WhatsApp |
| .env | Konfigurasi |
| main.go | Source code |
| wa-gateway(.exe) | Binary |

---

## ⚠️ Known Behavior (Normal)
- Log seperti:
```
failed to close WebSocket: EOF
```
➜ **NORMAL**, bisa diabaikan

---

## 📌 Disclaimer
Project ini **tidak berafiliasi dengan WhatsApp / Meta**.
Gunakan untuk **internal tools, testing, dan automation terbatas**.

---

Jika ingin lanjut:
- systemd service
- Dockerfile
- Webhook incoming message

Silakan lanjutkan sesuai kebutuhan 🚀

