package utils

import (
	"github.com/skip2/go-qrcode"
)

// QRService handles QR code generation
type QRService struct {
	// We can add state here if needed
}

// NewQRService creates a new QR service
func NewQRService() *QRService {
	return &QRService{}
}

// Generate creates a QR code from the given text
func (s *QRService) Generate(text string, size int) ([]byte, error) {
	// Generate the QR code
	qr, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return nil, err
	}

	// Convert to PNG
	png, err := qr.PNG(size)
	if err != nil {
		return nil, err
	}

	return png, nil
}
