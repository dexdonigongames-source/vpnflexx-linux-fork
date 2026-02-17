package connector

import "testing"

func TestSanitizeName(t *testing.T) {
	if got := sanitizeName("My VPN Node"); got != "My-VPN-Node" {
		t.Fatalf("unexpected name: %s", got)
	}
	if got := sanitizeName("   "); got != "vpnflexx-wireguard" {
		t.Fatalf("unexpected fallback: %s", got)
	}
}
