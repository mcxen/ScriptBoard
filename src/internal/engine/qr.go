package engine

// QRCodeSpec describes a native QR code rendered by the host (for pairing,
// Wi-Fi provisioning or two-factor login) without fetching an external image.
type QRCodeSpec struct {
	Value   string `json:"value"`
	Label   string `json:"label,omitempty"`
	Sub     string `json:"sub,omitempty"`
	Expires int64  `json:"expires,omitempty"` // unix ms
}
