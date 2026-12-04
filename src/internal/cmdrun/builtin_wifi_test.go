package cmdrun

import "testing"

func TestBuiltinWiFiSpecAndExtraction(t *testing.T) {
	sp := BuiltinWiFiSpec()
	if err := sp.Validate(); err != nil {
		t.Fatalf("BuiltinWiFiSpec Validate: %v", err)
	}
	if !IsTrustedBuiltin(sp) {
		t.Fatal("expected BuiltinWiFiSpec to be trusted builtin")
	}

	tampered := sp
	tampered.Command = "echo hi"
	if IsTrustedBuiltin(tampered) {
		t.Fatal("tampered net-wifi spec must not be trusted builtin")
	}

	sample := `STATUS=CONNECTED
HOST=MacBook-Pro
IFACE=en0
SSID=Office-5G-Pro
IP=10.0.0.127
GW=10.0.0.1
SUBNET=255.255.255.0
DNS=223.5.5.5, 114.114.114.114
MAC=c6:c9:c6:41:78:9b
SECURITY=WPA2 Personal
PHY=802.11ax
CHANNEL=161 (5GHz, 80MHz)
RSSI=-44
NOISE=-94
TXRATE=1200
COUNTRY=CN
LEASE_START=12/03/2026 22:43:57
LEASE_END=12/04/2026 00:43:57
`
	_, ext, err := ExtractAll([]byte(sample), sp.Extract)
	if err != nil {
		t.Fatalf("ExtractAll net-wifi: %v", err)
	}
	if ext["ssid"] != "Office-5G-Pro" || ext["ip"] != "10.0.0.127" || ext["gateway"] != "10.0.0.1" {
		t.Fatalf("unexpected extracted strings: %+v", ext)
	}
	if ext["rssi"] != float64(-44) || ext["txRate"] != float64(1200) {
		t.Fatalf("unexpected extracted numbers: rssi=%v txRate=%v", ext["rssi"], ext["txRate"])
	}
}
