package security

import (
	"strings"
	"testing"
)

func TestBuildNFTablesRules(t *testing.T) {
	rules, err := BuildNFTablesRules(Policy{VPNInterface: "tun0", BlockIPv6: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rules, "policy drop") {
		t.Fatal("expected default drop policy for kill switch")
	}
	if !strings.Contains(rules, "chain output6") {
		t.Fatal("expected ipv6 protection chain")
	}
}
