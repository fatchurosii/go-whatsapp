package models

// ConnectDeviceRequest represents the request to connect a new device
type ConnectDeviceRequest struct {
	DeviceID string `json:"device_id"`
}

// ConnectDeviceResponse represents the response after connecting a device
type ConnectDeviceResponse struct {
	Success  bool   `json:"success"`
	DeviceID string `json:"device_id"`
	Message  string `json:"message"`
}

// CreateDeviceRequest represents the request to create a new device with auto-generated ID
type CreateDeviceRequest struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
}

// CreateDeviceResponse represents the response after creating a device
type CreateDeviceResponse struct {
	Success  bool   `json:"success"`
	DeviceID string `json:"device_id"`
	Name     string `json:"name"`
	Message  string `json:"message"`
}

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	DeviceID string `json:"device_id"`
	Number   string `json:"number"`
	Message  string `json:"message"`
}

// SendMessageResponse represents the response after sending a message
type SendMessageResponse struct {
	Success  bool   `json:"success"`
	DeviceID string `json:"device_id"`
	ID       string `json:"id"`
}

// DeviceStatus represents the status of a device
type DeviceStatus struct {
	Success     bool   `json:"success"`
	DeviceID    string `json:"device_id"`
	Name        string `json:"name"`
	IsReady     bool   `json:"is_ready"`
	HasQR       bool   `json:"has_qr"`
	PhoneNumber string `json:"phone_number"`
}

// DeviceInfo represents basic device information
type DeviceInfo struct {
	DeviceID    string `json:"device_id"`
	Name        string `json:"name"`
	IsReady     bool   `json:"is_ready"`
	HasQR       bool   `json:"has_qr"`
	PhoneNumber string `json:"phone_number"`
}

// ListDevicesResponse represents the response for listing all devices
type ListDevicesResponse struct {
	Success bool         `json:"success"`
	Devices []DeviceInfo `json:"devices"`
}

// LogoutDeviceResponse represents the response after logging out a device
type LogoutDeviceResponse struct {
	Success  bool   `json:"success"`
	DeviceID string `json:"device_id"`
}

// HealthCheckResponse represents the response for health check
type HealthCheckResponse struct {
	Status      string `json:"status"`
	DeviceCount int    `json:"device_count"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
