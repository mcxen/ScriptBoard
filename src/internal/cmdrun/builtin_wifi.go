package cmdrun

// BuiltinWiFiID is the canonical ID for ScriptBoard's built-in read-only Wi-Fi inspection command.
const (
	BuiltinWiFiID      = "net-wifi"
	BuiltinWiFiShell   = "sh"
	BuiltinWiFiCommand = `OS="$(uname -s 2>/dev/null || echo Unknown)"
HOST="$(hostname -s 2>/dev/null || hostname 2>/dev/null || echo LOCAL-HOST)"
IFACE=""
SSID=""
IP=""
GW=""
SUBNET=""
DNS=""
MAC=""
SEC=""
PHY=""
CHAN=""
RSSI=""
NOISE=""
TXRATE=""
COUNTRY=""
LEASE_START=""
LEASE_END=""
STATUS="OFFLINE"

if [ "$OS" = "Darwin" ]; then
  IFACE="$(networksetup -listallhardwareports 2>/dev/null | awk '/Wi-Fi|AirPort/{getline; print $2; exit}')"
  [ -z "$IFACE" ] && IFACE="en0"
  SUMMARY="$(ipconfig getsummary "$IFACE" 2>/dev/null)"
  IP="$(ipconfig getifaddr "$IFACE" 2>/dev/null)"
  GW="$(route -n get default 2>/dev/null | awk '/gateway:/{print $2; exit}')"
  MAC="$(ifconfig "$IFACE" 2>/dev/null | awk '/ether /{print $2; exit}')"
  SUBNET="$(printf '%s\n' "$SUMMARY" | awk -F': ' '/subnet_mask/{print $2; exit}')"
  DNS="$(printf '%s\n' "$SUMMARY" | awk -F': ' '/domain_name_server/{gsub(/[{}]/,"",$2); print $2; exit}')"
  LEASE_START="$(printf '%s\n' "$SUMMARY" | awk -F' : ' '/LeaseStartTime/{print $2; exit}')"
  LEASE_END="$(printf '%s\n' "$SUMMARY" | awk -F' : ' '/LeaseExpirationTime/{print $2; exit}')"
  SSID="$(printf '%s\n' "$SUMMARY" | awk -F' : ' '/^[[:space:]]*SSID :/{print $2; exit}')"
  SEC="$(printf '%s\n' "$SUMMARY" | awk -F' : ' '/^[[:space:]]*Security :/{print $2; exit}')"
  ACTIVE="$(printf '%s\n' "$SUMMARY" | awk -F' : ' '/LinkStatusActive/{print $2; exit}')"

  AIRPORT="$(system_profiler SPAirPortDataType 2>/dev/null | awk '/Current Network Information:/{f=1;next} /Other Local Wi-Fi Networks:/{f=0} f')"
  if [ -n "$AIRPORT" ]; then
    PHY="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/PHY Mode:/{print $2; exit}')"
    CHAN="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/Channel:/{print $2; exit}')"
    COUNTRY="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/Country Code:/{print $2; exit}')"
    SEC_AP="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/Security:/{print $2; exit}')"
    [ -n "$SEC_AP" ] && SEC="$SEC_AP"
    SIGLINE="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/Signal \/ Noise:/{print $2; exit}')"
    RSSI="$(printf '%s\n' "$SIGLINE" | awk '{print $1}')"
    NOISE="$(printf '%s\n' "$SIGLINE" | awk '{print $4}')"
    TXRATE="$(printf '%s\n' "$AIRPORT" | awk -F': ' '/Transmit Rate:/{print $2; exit}')"
  fi

  if [ -z "$SSID" ] || [ "$SSID" = "<redacted>" ]; then
    PREF="$(networksetup -listpreferredwirelessnetworks "$IFACE" 2>/dev/null | sed -n '2p' | sed 's/^[[:space:]]*//')"
    if [ -n "$PREF" ]; then
      SSID="$PREF"
    fi
  fi

  if [ "$ACTIVE" = "TRUE" ] || [ -n "$IP" ]; then
    STATUS="CONNECTED"
  fi
else
  if command -v nmcli >/dev/null 2>&1; then
    LINE="$(nmcli -t -f ACTIVE,SSID,DEVICE,SIGNAL,SECURITY,CHAN,RATE dev wifi 2>/dev/null | awk -F: '$1=="yes"{print; exit}')"
    if [ -n "$LINE" ]; then
      STATUS="CONNECTED"
      SSID="$(printf '%s' "$LINE" | awk -F: '{print $2}')"
      IFACE="$(printf '%s' "$LINE" | awk -F: '{print $3}')"
      SIG="$(printf '%s' "$LINE" | awk -F: '{print $4}')"
      SEC="$(printf '%s' "$LINE" | awk -F: '{print $5}')"
      CHAN="$(printf '%s' "$LINE" | awk -F: '{print $6}')"
      TXRATE="$(printf '%s' "$LINE" | awk -F: '{print $7}' | awk '{print $1}')"
      if [ -n "$SIG" ]; then
        RSSI="$((SIG / 2 - 100))"
      fi
    fi
  elif command -v iwgetid >/dev/null 2>&1; then
    SSID="$(iwgetid -r 2>/dev/null)"
    [ -n "$SSID" ] && STATUS="CONNECTED"
  fi
  if [ -z "$IFACE" ] && command -v ip >/dev/null 2>&1; then
    IFACE="$(ip route show default 2>/dev/null | awk '/default/{print $5; exit}')"
  fi
  if [ -n "$IFACE" ] && command -v ip >/dev/null 2>&1; then
    IP="$(ip -4 addr show dev "$IFACE" 2>/dev/null | awk '/inet /{split($2,a,"/"); print a[1]; exit}')"
    GW="$(ip route show default dev "$IFACE" 2>/dev/null | awk '/default/{print $3; exit}')"
    MAC="$(cat "/sys/class/net/$IFACE/address" 2>/dev/null)"
  fi
  DNS="$(awk '/^nameserver/{printf "%s%s", sep, $2; sep=", "} END{print ""}' /etc/resolv.conf 2>/dev/null)"
fi

printf 'STATUS=%s\n' "$STATUS"
printf 'HOST=%s\n' "$HOST"
printf 'IFACE=%s\n' "$IFACE"
printf 'SSID=%s\n' "$SSID"
printf 'IP=%s\n' "$IP"
printf 'GW=%s\n' "$GW"
printf 'SUBNET=%s\n' "$SUBNET"
printf 'DNS=%s\n' "$DNS"
printf 'MAC=%s\n' "$MAC"
printf 'SECURITY=%s\n' "$SEC"
printf 'PHY=%s\n' "$PHY"
printf 'CHANNEL=%s\n' "$CHAN"
printf 'RSSI=%s\n' "$RSSI"
printf 'NOISE=%s\n' "$NOISE"
printf 'TXRATE=%s\n' "$TXRATE"
printf 'COUNTRY=%s\n' "$COUNTRY"
printf 'LEASE_START=%s\n' "$LEASE_START"
printf 'LEASE_END=%s\n' "$LEASE_END"
`
)

// BuiltinWiFiSpec returns the built-in read-only Wi-Fi network info command specification.
func BuiltinWiFiSpec() Spec {
	return Spec{
		ID:          BuiltinWiFiID,
		Name:        "本机 Wi-Fi 信息",
		Description: "只读获取当前设备的 Wi-Fi 网络名称、局域网 IP、网关、频段信道、信号强度与加密方式（不读取系统密码）",
		Shell:       BuiltinWiFiShell,
		Command:     BuiltinWiFiCommand,
		Every:       0,
		Timeout:     8,
		MaxHistory:  50,
		Builtin:     true,
		Extract: []ExtractRule{
			{Name: "status", Kind: KindRegex, Pattern: `(?m)^STATUS=(.+)$`, Type: "string"},
			{Name: "host", Kind: KindRegex, Pattern: `(?m)^HOST=(.+)$`, Type: "string"},
			{Name: "iface", Kind: KindRegex, Pattern: `(?m)^IFACE=(.+)$`, Type: "string"},
			{Name: "ssid", Kind: KindRegex, Pattern: `(?m)^SSID=(.+)$`, Type: "string"},
			{Name: "ip", Kind: KindRegex, Pattern: `(?m)^IP=(.+)$`, Type: "string"},
			{Name: "gateway", Kind: KindRegex, Pattern: `(?m)^GW=(.+)$`, Type: "string"},
			{Name: "subnet", Kind: KindRegex, Pattern: `(?m)^SUBNET=(.+)$`, Type: "string"},
			{Name: "dns", Kind: KindRegex, Pattern: `(?m)^DNS=(.+)$`, Type: "string"},
			{Name: "mac", Kind: KindRegex, Pattern: `(?m)^MAC=(.+)$`, Type: "string"},
			{Name: "security", Kind: KindRegex, Pattern: `(?m)^SECURITY=(.+)$`, Type: "string"},
			{Name: "phy", Kind: KindRegex, Pattern: `(?m)^PHY=(.+)$`, Type: "string"},
			{Name: "channel", Kind: KindRegex, Pattern: `(?m)^CHANNEL=(.+)$`, Type: "string"},
			{Name: "rssi", Kind: KindRegex, Pattern: `(?m)^RSSI=(-?[0-9]+)$`, Type: "number"},
			{Name: "noise", Kind: KindRegex, Pattern: `(?m)^NOISE=(-?[0-9]+)$`, Type: "number"},
			{Name: "txRate", Kind: KindRegex, Pattern: `(?m)^TXRATE=([0-9]+(?:\.[0-9]+)?)$`, Type: "number"},
			{Name: "country", Kind: KindRegex, Pattern: `(?m)^COUNTRY=(.+)$`, Type: "string"},
			{Name: "leaseStart", Kind: KindRegex, Pattern: `(?m)^LEASE_START=(.+)$`, Type: "string"},
			{Name: "leaseEnd", Kind: KindRegex, Pattern: `(?m)^LEASE_END=(.+)$`, Type: "string"},
		},
		Display: builtinWiFiDisplayStyle(),
	}
}

func builtinWiFiDisplayStyle() *DisplayStyle {
	dec0 := 0
	return &DisplayStyle{
		PrimaryField: "ssid",
		Variant:      StyleVariantDefault,
		Fields: map[string]FieldStyle{
			"ssid":     {Label: "网络名称"},
			"ip":       {Label: "局域网 IP"},
			"gateway":  {Label: "网关"},
			"channel":  {Label: "信道与频段"},
			"rssi":     {Label: "信号强度", Unit: "dBm", Decimals: &dec0},
			"txRate":   {Label: "协商速率", Unit: "Mbps", Decimals: &dec0},
			"security": {Label: "加密方式"},
			"phy":      {Label: "协议标准"},
		},
	}
}
