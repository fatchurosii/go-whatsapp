package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"wa-gateway/internal/models"
	"wa-gateway/internal/service"

	"github.com/skip2/go-qrcode"
)

// WhatsAppHandler handles WhatsApp-related HTTP requests
type WhatsAppHandler struct {
	service *service.WhatsAppService
}

// NewWhatsAppHandler creates a new WhatsApp handler
func NewWhatsAppHandler(service *service.WhatsAppService) *WhatsAppHandler {
	return &WhatsAppHandler{
		service: service,
	}
}

// HealthCheck handles the health check endpoint
func (h *WhatsAppHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := models.HealthCheckResponse{
		Status:      "running",
		DeviceCount: h.service.GetDeviceCount(),
	}

	respondJSON(w, http.StatusOK, response)
}

// ListDevices handles listing all connected devices
func (h *WhatsAppHandler) ListDevices(w http.ResponseWriter, r *http.Request) {
	devices := h.service.ListDevices()

	// Convert to DeviceInfo models
	deviceInfos := make([]models.DeviceInfo, 0, len(devices))
	for _, device := range devices {
		name := ""
		if device["name"] != nil {
			name = device["name"].(string)
		}
		deviceInfos = append(deviceInfos, models.DeviceInfo{
			DeviceID:    device["device_id"].(string),
			Name:        name,
			IsReady:     device["is_ready"].(bool),
			HasQR:       device["has_qr"].(bool),
			PhoneNumber: device["phone_number"].(string),
		})
	}

	response := models.ListDevicesResponse{
		Success: true,
		Devices: deviceInfos,
	}

	respondJSON(w, http.StatusOK, response)
}

// ConnectDevice handles connecting a new device
func (h *WhatsAppHandler) ConnectDevice(w http.ResponseWriter, r *http.Request) {
	var req models.ConnectDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.DeviceID == "" {
		respondError(w, http.StatusBadRequest, "device_id is required", "")
		return
	}

	if err := h.service.ConnectDevice(req.DeviceID); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to connect device", err.Error())
		return
	}

	response := models.ConnectDeviceResponse{
		Success:  true,
		DeviceID: req.DeviceID,
		Message:  "Device connected. Please scan QR code if needed.",
	}

	respondJSON(w, http.StatusOK, response)
}

// CreateDevice handles creating a new device with auto-generated ID
func (h *WhatsAppHandler) CreateDevice(w http.ResponseWriter, r *http.Request) {
	var req models.CreateDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", "")
		return
	}

	if req.PhoneNumber == "" {
		respondError(w, http.StatusBadRequest, "phone_number is required", "")
		return
	}

	deviceID, _, err := h.service.CreateDevice(req.Name, req.PhoneNumber)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create device", err.Error())
		return
	}

	response := models.CreateDeviceResponse{
		Success:  true,
		DeviceID: deviceID,
		Name:     req.Name,
		Message:  "Device created successfully. Please scan QR code to activate.",
	}

	respondJSON(w, http.StatusOK, response)
}

// GetQRCode handles retrieving the QR code for a device
func (h *WhatsAppHandler) GetQRCode(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		respondError(w, http.StatusBadRequest, "device_id is required", "")
		return
	}

	qrCode, err := h.service.GetQRCode(deviceID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "QR not available", err.Error())
		return
	}

	// Generate QR code image
	png, err := qrcode.Encode(qrCode, qrcode.Medium, 256)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate QR code", err.Error())
		return
	}

	// Convert to base64
	base64QR := base64.StdEncoding.EncodeToString(png)

	// Return HTML page with QR code
	w.Header().Set("Content-Type", "text/html")
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>WhatsApp QR Code</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			min-height: 100vh;
			margin: 0;
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		}
		.container {
			background: white;
			padding: 2rem;
			border-radius: 10px;
			box-shadow: 0 10px 25px rgba(0,0,0,0.2);
			text-align: center;
		}
		h2 {
			color: #333;
			margin-bottom: 0.5rem;
		}
		.device-id {
			color: #667eea;
			font-weight: bold;
			font-size: 1.2rem;
			margin-bottom: 1.5rem;
		}
		img {
			border: 3px solid #667eea;
			border-radius: 10px;
			padding: 1rem;
			background: white;
		}
		.instructions {
			margin-top: 1.5rem;
			color: #666;
			font-size: 0.9rem;
			line-height: 1.6;
		}
	</style>
</head>
<body>
	<div class="container">
		<h2>📱 Scan WhatsApp QR Code</h2>
		<div class="device-id">Device: ` + deviceID + `</div>
		<img src="data:image/png;base64,` + base64QR + `" alt="QR Code" />
		<div class="instructions">
			<p><strong>How to scan:</strong></p>
			<p>1. Open WhatsApp on your phone</p>
			<p>2. Tap Menu (⋮) → Linked Devices</p>
			<p>3. Tap "Link a Device"</p>
			<p>4. Scan this QR code</p>
		</div>
	</div>
</body>
</html>
	`
	w.Write([]byte(html))
}

// GetDeviceStatus handles retrieving device status
func (h *WhatsAppHandler) GetDeviceStatus(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		respondError(w, http.StatusBadRequest, "device_id is required", "")
		return
	}

	status, err := h.service.GetDeviceStatus(deviceID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Device not found", err.Error())
		return
	}

	name := ""
	if status["name"] != nil {
		name = status["name"].(string)
	}

	response := models.DeviceStatus{
		Success:     true,
		DeviceID:    status["device_id"].(string),
		Name:        name,
		IsReady:     status["is_ready"].(bool),
		HasQR:       status["has_qr"].(bool),
		PhoneNumber: status["phone_number"].(string),
	}

	respondJSON(w, http.StatusOK, response)
}

// SendMessage handles sending a WhatsApp message
func (h *WhatsAppHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	var req models.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if req.DeviceID == "" {
		respondError(w, http.StatusBadRequest, "device_id is required", "")
		return
	}

	if req.Number == "" {
		respondError(w, http.StatusBadRequest, "number is required", "")
		return
	}

	if req.Message == "" {
		respondError(w, http.StatusBadRequest, "message is required", "")
		return
	}

	messageID, err := h.service.SendMessage(req.DeviceID, req.Number, req.Message)
	if err != nil {
		respondError(w, http.StatusServiceUnavailable, "Failed to send message", err.Error())
		return
	}

	response := models.SendMessageResponse{
		Success:  true,
		DeviceID: req.DeviceID,
		ID:       messageID,
	}

	respondJSON(w, http.StatusOK, response)
}

// LogoutDevice handles logging out a device
func (h *WhatsAppHandler) LogoutDevice(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		respondError(w, http.StatusBadRequest, "device_id is required", "")
		return
	}

	// Run logout in goroutine to avoid blocking
	go h.service.ResetDevice(deviceID)

	response := models.LogoutDeviceResponse{
		Success:  true,
		DeviceID: deviceID,
	}

	respondJSON(w, http.StatusOK, response)
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error response
func respondError(w http.ResponseWriter, statusCode int, message, details string) {
	response := models.ErrorResponse{
		Error:   message,
		Message: details,
	}
	respondJSON(w, statusCode, response)
}
