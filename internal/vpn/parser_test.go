package vpn

import "testing"

func TestParseText(t *testing.T) {
	input := `
# comment
vless://id@178.154.224.33:443?security=reality#Austria
wireguard://user@10.0.0.1:51820?public_key=x#WG
`
	cfgs, err := ParseText(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfgs) != 2 {
		t.Fatalf("expected 2 configs, got %d", len(cfgs))
	}
	if cfgs[0].Protocol != "vless" {
		t.Fatalf("unexpected protocol: %s", cfgs[0].Protocol)
	}
}
