package security

import (
	"fmt"
	"strings"
)

type Policy struct {
	VPNInterface      string
	AllowLAN          bool
	BlockIPv6         bool
	AllowedDirectApps []string
	DNSResolvers      []string
}

func BuildNFTablesRules(p Policy) (string, error) {
	if strings.TrimSpace(p.VPNInterface) == "" {
		return "", fmt.Errorf("vpn interface is required")
	}
	if len(p.DNSResolvers) == 0 {
		p.DNSResolvers = []string{"1.1.1.1", "9.9.9.9"}
	}

	var b strings.Builder
	b.WriteString("table inet vpnflexx {\n")
	b.WriteString("  chain output {\n")
	b.WriteString("    type filter hook output priority 0; policy drop;\n")
	b.WriteString("    ct state established,related accept\n")
	b.WriteString("    oifname \"lo\" accept\n")
	if p.AllowLAN {
		b.WriteString("    ip daddr 10.0.0.0/8 accept\n")
		b.WriteString("    ip daddr 172.16.0.0/12 accept\n")
		b.WriteString("    ip daddr 192.168.0.0/16 accept\n")
	}
	for _, dns := range p.DNSResolvers {
		b.WriteString(fmt.Sprintf("    ip daddr %s udp dport 53 oifname \"%s\" accept\n", dns, p.VPNInterface))
	}
	b.WriteString(fmt.Sprintf("    oifname \"%s\" accept\n", p.VPNInterface))
	b.WriteString("  }\n")

	if p.BlockIPv6 {
		b.WriteString("  chain output6 {\n")
		b.WriteString("    type filter hook output priority 0; policy drop;\n")
		b.WriteString("  }\n")
	}

	b.WriteString("}\n")

	if len(p.AllowedDirectApps) > 0 {
		b.WriteString("\n# Split tunneling note:\n")
		for _, app := range p.AllowedDirectApps {
			b.WriteString(fmt.Sprintf("# - route process '%s' via main table using cgroup/net_cls integration\n", app))
		}
	}

	return b.String(), nil
}
