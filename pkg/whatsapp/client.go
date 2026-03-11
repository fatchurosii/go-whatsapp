package whatsapp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// DeviceMetadata represents metadata for a device
type DeviceMetadata struct {
	Name        string
	PhoneNumber string
}

// DeviceClient represents a WhatsApp device client
type DeviceClient struct {
	Client   *whatsmeow.Client
	QRString string
	IsReady  bool
	Metadata DeviceMetadata
	lock     sync.RWMutex
}

// Manager manages multiple WhatsApp device clients
type Manager struct {
	devices map[string]*DeviceClient
	mu      sync.RWMutex
}

// NewManager creates a new WhatsApp manager
func NewManager() *Manager {
	return &Manager{
		devices: make(map[string]*DeviceClient),
	}
}

// ConnectDevice initializes and connects a new WhatsApp device
func (m *Manager) ConnectDevice(deviceID string) error {
	return m.ConnectDeviceWithMetadata(deviceID, DeviceMetadata{})
}

// ConnectDeviceWithMetadata initializes and connects a new WhatsApp device with metadata
func (m *Manager) ConnectDeviceWithMetadata(deviceID string, metadata DeviceMetadata) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if device already exists
	if _, exists := m.devices[deviceID]; exists {
		return fmt.Errorf("device %s already exists", deviceID)
	}

	// Create device client
	deviceClient, err := m.createDeviceClient(deviceID, metadata)
	if err != nil {
		return fmt.Errorf("failed to create device client: %w", err)
	}

	// Store device
	m.devices[deviceID] = deviceClient

	return nil
}

// CreateDevice creates a new device with auto-generated ID
func (m *Manager) CreateDevice(name, phoneNumber string) (string, error) {
	// Generate unique device ID
	deviceID := m.generateDeviceID(name)

	// Connect device with metadata
	metadata := DeviceMetadata{
		Name:        name,
		PhoneNumber: phoneNumber,
	}

	err := m.ConnectDeviceWithMetadata(deviceID, metadata)
	if err != nil {
		return "", err
	}

	return deviceID, nil
}

// generateDeviceID generates a unique device ID based on name
func (m *Manager) generateDeviceID(name string) string {
	// Sanitize name (remove spaces, lowercase)
	sanitized := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	sanitized = strings.ReplaceAll(sanitized, "_", "-")

	// Remove special characters, keep only alphanumeric and dash
	var cleaned strings.Builder
	for _, r := range sanitized {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			cleaned.WriteRune(r)
		}
	}
	sanitized = cleaned.String()

	// Limit length
	if len(sanitized) > 20 {
		sanitized = sanitized[:20]
	}

	// Generate random suffix
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	randomSuffix := hex.EncodeToString(randomBytes)

	// Combine: name-timestamp-random
	timestamp := time.Now().Unix()
	deviceID := fmt.Sprintf("%s-%d-%s", sanitized, timestamp, randomSuffix)

	return deviceID
}

// createDeviceClient creates and initializes a device client
func (m *Manager) createDeviceClient(deviceID string, metadata DeviceMetadata) (*DeviceClient, error) {
	logger := waLog.Stdout(fmt.Sprintf("WA-%s", deviceID), "INFO", true)

	// Create database container
	dbPath := fmt.Sprintf("file:session_%s.db?_foreign_keys=on", deviceID)
	container, err := sqlstore.New(context.Background(), "sqlite3", dbPath, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}

	// Get first device from store
	device, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	// Create WhatsApp client
	client := whatsmeow.NewClient(device, logger)

	deviceClient := &DeviceClient{
		Client:   client,
		QRString: "",
		IsReady:  false,
		Metadata: metadata,
	}

	// Setup QR channel if device not logged in
	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())
		go m.handleQRChannel(deviceID, deviceClient, qrChan)
	}

	// Add event handler
	client.AddEventHandler(m.createEventHandler(deviceID, deviceClient))

	// Connect to WhatsApp
	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	if metadata.Name != "" {
		log.Printf("[WhatsApp] Device %s (%s) initialized\n", deviceID, metadata.Name)
	} else {
		log.Printf("[WhatsApp] Device %s initialized\n", deviceID)
	}

	return deviceClient, nil
}

// handleQRChannel handles QR code generation
func (m *Manager) handleQRChannel(deviceID string, deviceClient *DeviceClient, qrChan <-chan whatsmeow.QRChannelItem) {
	for evt := range qrChan {
		if evt.Event == "code" {
			deviceClient.lock.Lock()
			deviceClient.QRString = evt.Code
			deviceClient.lock.Unlock()
			log.Printf("[QR] QR code received for device %s\n", deviceID)
		}
	}
}

// createEventHandler creates an event handler for the device
func (m *Manager) createEventHandler(deviceID string, deviceClient *DeviceClient) func(interface{}) {
	return func(evt interface{}) {
		switch evt.(type) {
		case *events.Connected:
			deviceClient.lock.Lock()
			deviceClient.IsReady = true
			deviceClient.QRString = ""
			deviceClient.lock.Unlock()
			log.Printf("[WhatsApp] Device %s connected\n", deviceID)

		case *events.Disconnected:
			deviceClient.lock.Lock()
			deviceClient.IsReady = false
			deviceClient.lock.Unlock()
			log.Printf("[WhatsApp] Device %s disconnected\n", deviceID)
		}
	}
}

// GetDevice returns a device client by ID
func (m *Manager) GetDevice(deviceID string) (*DeviceClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	device, exists := m.devices[deviceID]
	if !exists {
		return nil, fmt.Errorf("device %s not found", deviceID)
	}

	return device, nil
}

// GetAllDevices returns information about all devices
func (m *Manager) GetAllDevices() []map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	devices := make([]map[string]interface{}, 0, len(m.devices))

	for deviceID, deviceClient := range m.devices {
		deviceClient.lock.RLock()
		isReady := deviceClient.IsReady
		hasQR := deviceClient.QRString != ""
		metadata := deviceClient.Metadata
		var phoneNumber string
		if deviceClient.Client != nil && deviceClient.Client.Store.ID != nil {
			phoneNumber = deviceClient.Client.Store.ID.User
		}
		deviceClient.lock.RUnlock()

		devices = append(devices, map[string]interface{}{
			"device_id":    deviceID,
			"name":         metadata.Name,
			"is_ready":     isReady,
			"has_qr":       hasQR,
			"phone_number": phoneNumber,
		})
	}

	return devices
}

// GetDeviceCount returns the number of connected devices
func (m *Manager) GetDeviceCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.devices)
}

// DisconnectDevice disconnects and removes a device
func (m *Manager) DisconnectDevice(deviceID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	deviceClient, exists := m.devices[deviceID]
	if !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	deviceClient.lock.Lock()
	defer deviceClient.lock.Unlock()

	if deviceClient.Client != nil {
		deviceClient.Client.Disconnect()
		deviceClient.Client = nil
	}

	delete(m.devices, deviceID)
	log.Printf("[WhatsApp] Device %s disconnected\n", deviceID)

	return nil
}

// DisconnectAll disconnects all devices
func (m *Manager) DisconnectAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for deviceID, deviceClient := range m.devices {
		deviceClient.lock.Lock()
		if deviceClient.Client != nil {
			deviceClient.Client.Disconnect()
		}
		deviceClient.lock.Unlock()
		log.Printf("[WhatsApp] Device %s disconnected\n", deviceID)
	}

	m.devices = make(map[string]*DeviceClient)
}

// SendMessage sends a text message using the specified device
func (m *Manager) SendMessage(deviceID, number, message string) (string, error) {
	deviceClient, err := m.GetDevice(deviceID)
	if err != nil {
		return "", err
	}

	deviceClient.lock.RLock()
	ready := deviceClient.IsReady
	client := deviceClient.Client
	deviceClient.lock.RUnlock()

	if !ready || client == nil {
		return "", fmt.Errorf("device %s is not ready", deviceID)
	}

	// Format phone number to JID
	jid := types.NewJID(formatNumber(number), types.DefaultUserServer)

	// Create message
	msg := &waProto.Message{
		Conversation: proto.String(message),
	}

	// Send message
	resp, err := client.SendMessage(context.Background(), jid, msg)
	if err != nil {
		return "", fmt.Errorf("failed to send message: %w", err)
	}

	return resp.ID, nil
}

// GetQRCode returns the QR code string for a device
func (d *DeviceClient) GetQRCode() string {
	d.lock.RLock()
	defer d.lock.RUnlock()
	return d.QRString
}

// IsDeviceReady returns whether the device is ready
func (d *DeviceClient) IsDeviceReady() bool {
	d.lock.RLock()
	defer d.lock.RUnlock()
	return d.IsReady
}

// GetPhoneNumber returns the phone number associated with the device
func (d *DeviceClient) GetPhoneNumber() string {
	d.lock.RLock()
	defer d.lock.RUnlock()

	if d.Client != nil && d.Client.Store.ID != nil {
		return d.Client.Store.ID.User
	}
	return ""
}

// GetMetadata returns the metadata of the device
func (d *DeviceClient) GetMetadata() DeviceMetadata {
	d.lock.RLock()
	defer d.lock.RUnlock()
	return d.Metadata
}

// formatNumber formats a phone number to Indonesian format
func formatNumber(number string) string {
	// Remove any spaces or special characters
	if len(number) > 0 && number[0] == '0' {
		return "62" + number[1:]
	}
	return number
}
