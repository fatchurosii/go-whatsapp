package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/skip2/go-qrcode"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// =======================
// Global State
// =======================

var (
	port     string
	apiToken string

	client     *whatsmeow.Client
	clientLock sync.Mutex

	stateLock sync.RWMutex
	qrString  string
	isReady   bool
)

// =======================
// Utils
// =======================

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// =======================
// Main
// =======================

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("[ENV] .env not found, using system env")
	}

	port = getEnv("PORT", "3000")
	apiToken = getEnv("API_TOKEN", "your-secret-token")

	initWhatsApp()

	http.HandleFunc("/", healthHandler)
	http.HandleFunc("/qr", authMiddleware(qrHandler))
	http.HandleFunc("/send-message", authMiddleware(sendMessageHandler))
	http.HandleFunc("/logout", authMiddleware(logoutHandler))

	server := &http.Server{Addr: ":" + port}

	go func() {
		log.Printf("[SERVER] running on :%s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("[PROCESS] shutting down...")
	safeDisconnect()
	_ = server.Close()
}

// =======================
// WhatsApp Setup
// =======================

func initWhatsApp() {
	clientLock.Lock()
	defer clientLock.Unlock()

	logger := waLog.Stdout("WA", "INFO", true)

	container, err := sqlstore.New(
		context.Background(),
		"sqlite3",
		"file:session.db?_foreign_keys=on",
		logger,
	)
	if err != nil {
		log.Fatal(err)
	}

	device, err := container.GetFirstDevice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	client = whatsmeow.NewClient(device, logger)

	// QR login
	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())
		go func() {
			for evt := range qrChan {
				if evt.Event == "code" {
					stateLock.Lock()
					qrString = evt.Code
					stateLock.Unlock()
					log.Println("[QR] received")
				}
			}
		}()
	}

	client.AddEventHandler(func(evt interface{}) {
		switch evt.(type) {

		case *events.Connected:
			stateLock.Lock()
			isReady = true
			qrString = ""
			stateLock.Unlock()
			log.Println("[WHATSAPP] connected")

		case *events.Disconnected:
			stateLock.Lock()
			isReady = false
			stateLock.Unlock()
			log.Println("[WHATSAPP] disconnected")
		}
	})

	if err := client.Connect(); err != nil {
		log.Fatal(err)
	}
}

func safeDisconnect() {
	clientLock.Lock()
	defer clientLock.Unlock()

	if client != nil {
		client.Disconnect()
		client = nil
	}
}

func resetClient() {
	safeDisconnect()

	_ = os.Remove("session.db")

	stateLock.Lock()
	qrString = ""
	isReady = false
	stateLock.Unlock()

	time.Sleep(2 * time.Second)
	initWhatsApp()
}

// =======================
// Middleware
// =======================

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			auth = "Bearer " + r.URL.Query().Get("token")
		}

		if !strings.HasPrefix(auth, "Bearer ") ||
			strings.TrimPrefix(auth, "Bearer ") != apiToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

// =======================
// Handlers
// =======================

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	stateLock.RLock()
	ready := isReady
	stateLock.RUnlock()

	json.NewEncoder(w).Encode(map[string]string{
		"status":   "running",
		"whatsapp": ternary(ready, "connected", "disconnected"),
	})
}

func qrHandler(w http.ResponseWriter, _ *http.Request) {
	stateLock.RLock()
	qr := qrString
	stateLock.RUnlock()

	if qr == "" {
		http.Error(w, "QR not available", http.StatusBadRequest)
		return
	}

	png, _ := qrcode.Encode(qr, qrcode.Medium, 256)
	base64QR := base64.StdEncoding.EncodeToString(png)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`
		<h2>Scan WhatsApp QR</h2>
		<img src="data:image/png;base64,` + base64QR + `" />
	`))
}

func sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	stateLock.RLock()
	ready := isReady
	stateLock.RUnlock()

	clientLock.Lock()
	c := client
	clientLock.Unlock()

	if !ready || c == nil {
		http.Error(w, "WhatsApp not ready", http.StatusServiceUnavailable)
		return
	}

	var body struct {
		Number  string `json:"number"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	jid := types.NewJID(formatNumber(body.Number), types.DefaultUserServer)
	msg := &waProto.Message{Conversation: proto.String(body.Message)}

	resp, err := c.SendMessage(context.Background(), jid, msg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"id":      resp.ID,
	})
}

func logoutHandler(w http.ResponseWriter, _ *http.Request) {
	go resetClient()
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
	})
}

// =======================
// Helpers
// =======================

func formatNumber(n string) string {
	if strings.HasPrefix(n, "0") {
		return "62" + n[1:]
	}
	return n
}

func ternary[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
