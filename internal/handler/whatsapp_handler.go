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
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>WhatsApp QR - ` + deviceID + `</title>
	<style>
		* {
			margin: 0;
			padding: 0;
			box-sizing: border-box;
		}

		body {
			font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
			background: #f5f5f5;
			min-height: 100vh;
			display: flex;
			align-items: center;
			justify-content: center;
			padding: 20px;
		}

		.container {
			background: white;
			padding: 2rem;
			border-radius: 8px;
			box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
			text-align: center;
		}

		.device-id {
			color: #666;
			font-size: 0.875rem;
			margin-bottom: 1.5rem;
			font-family: monospace;
		}

		.qr-wrapper {
			background: white;
			padding: 1rem;
			border-radius: 4px;
			display: inline-block;
		}

		.qr-wrapper img {
			display: block;
			width: 280px;
			height: 280px;
		}

		@media (max-width: 640px) {
			.container {
				padding: 1.5rem;
			}

			.qr-wrapper img {
				width: 240px;
				height: 240px;
			}
		}

		@media (max-width: 480px) {
			.container {
				padding: 1rem;
			}

			.device-id {
				font-size: 0.75rem;
			}

			.qr-wrapper img {
				width: 200px;
				height: 200px;
			}
		}

		@media (max-width: 360px) {
			.qr-wrapper img {
				width: 180px;
				height: 180px;
			}
		}
	</style>
</head>
<body>
	<div class="container">
		<div class="device-id">` + deviceID + `</div>
		<div class="qr-wrapper">
			<img src="data:image/png;base64,` + base64QR + `" alt="QR Code" />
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
