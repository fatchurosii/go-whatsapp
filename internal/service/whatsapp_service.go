package service

import (
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"wa-gateway/pkg/whatsapp"
)

// WhatsAppService provides business logic for WhatsApp operations
type WhatsAppService struct {
	manager *whatsapp.Manager
}

// NewWhatsAppService creates a new WhatsApp service
func NewWhatsAppService(manager *whatsapp.Manager) *WhatsAppService {
	return &WhatsAppService{
		manager: manager,
	}
}

// ConnectDevice connects a new WhatsApp device
func (s *WhatsAppService) ConnectDevice(deviceID string) error {
	if deviceID == "" {
		return fmt.Errorf("device_id cannot be empty")
	}

	return s.manager.ConnectDevice(deviceID)
}

// CreateDevice creates a new device with auto-generated ID
func (s *WhatsAppService) CreateDevice(name, phoneNumber string) (string, map[string]interface{}, error) {
	if name == "" {
		return "", nil, fmt.Errorf("name cannot be empty")
	}

	if phoneNumber == "" {
		return "", nil, fmt.Errorf("phone_number cannot be empty")
	}

	deviceID, err := s.manager.CreateDevice(name, phoneNumber)
	if err != nil {
		return "", nil, err
	}

	// Get device info
	device, err := s.manager.GetDevice(deviceID)
	if err != nil {
		return "", nil, err
	}

	metadata := device.GetMetadata()

	deviceInfo := map[string]interface{}{
		"device_id":    deviceID,
		"name":         metadata.Name,
		"phone_number": metadata.PhoneNumber,
	}

	return deviceID, deviceInfo, nil
}

// GetDeviceStatus returns the status of a specific device
func (s *WhatsAppService) GetDeviceStatus(deviceID string) (map[string]interface{}, error) {
	device, err := s.manager.GetDevice(deviceID)
	if err != nil {
		return nil, err
	}

	metadata := device.GetMetadata()

	return map[string]interface{}{
		"device_id":    deviceID,
		"name":         metadata.Name,
		"is_ready":     device.IsDeviceReady(),
		"has_qr":       device.GetQRCode() != "",
		"phone_number": device.GetPhoneNumber(),
	}, nil
}

// GetQRCode returns the QR code for a device
func (s *WhatsAppService) GetQRCode(deviceID string) (string, error) {
	device, err := s.manager.GetDevice(deviceID)
	if err != nil {
		return "", err
	}

	qrCode := device.GetQRCode()
	if qrCode == "" {
		return "", fmt.Errorf("QR code not available for device %s", deviceID)
	}

	return qrCode, nil
}

// ListDevices returns a list of all connected devices
func (s *WhatsAppService) ListDevices() []map[string]interface{} {
	return s.manager.GetAllDevices()
}

// GetDeviceCount returns the total number of connected devices
func (s *WhatsAppService) GetDeviceCount() int {
	return s.manager.GetDeviceCount()
}

// SendMessage sends a message using the specified device
func (s *WhatsAppService) SendMessage(deviceID, number, message string) (string, error) {
	if deviceID == "" {
		return "", fmt.Errorf("device_id is required")
	}

	if number == "" {
		return "", fmt.Errorf("number is required")
	}

	if message == "" {
		return "", fmt.Errorf("message is required")
	}

	return s.manager.SendMessage(deviceID, number, message)
}

// LogoutDevice logs out a device and removes its session
func (s *WhatsAppService) LogoutDevice(deviceID string) error {
	// Disconnect the device
	if err := s.manager.DisconnectDevice(deviceID); err != nil {
		return err
	}

	// Remove session database file
	dbPath := fmt.Sprintf("session_%s.db", deviceID)
	_ = os.Remove(dbPath)

	return nil
}

// ResetDevice resets a device by logging out and reconnecting
func (s *WhatsAppService) ResetDevice(deviceID string) error {
	// Logout first
	if err := s.LogoutDevice(deviceID); err != nil {
		return err
	}

	// Wait a bit before reconnecting
	time.Sleep(2 * time.Second)

	// Reconnect
	return s.ConnectDevice(deviceID)
}

// DisconnectAllDevices disconnects all connected devices
func (s *WhatsAppService) DisconnectAllDevices() {
	s.manager.DisconnectAll()
}
