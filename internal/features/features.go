package features

type Item struct {
	Name   string `json:"name"`
	Tier   string `json:"tier"`
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

func Catalog() []Item {
	return []Item{
		{Name: "Kill Switch", Tier: "base", Status: "implemented", Notes: "nftables policy generator"},
		{Name: "Split Tunneling", Tier: "base", Status: "implemented", Notes: "direct-app allow list policy notes"},
		{Name: "WireGuard/VLESS/Shadowsocks", Tier: "base", Status: "implemented", Notes: "link parser supports protocols"},
		{Name: "DNS/IPv6 Leak Protection", Tier: "base", Status: "implemented", Notes: "DNS pinning + IPv6 drop rule"},
		{Name: "Auto-connect", Tier: "base", Status: "planned", Notes: "to be wired with NetworkManager dispatcher"},
		{Name: "No-Logs Policy", Tier: "base", Status: "documented", Notes: "local mode stores no session logs"},
		{Name: "Stealth Mode", Tier: "advanced", Status: "planned", Notes: "xray reality / tls camouflage profile"},
		{Name: "Double VPN", Tier: "advanced", Status: "planned", Notes: "chained outbound profiles"},
		{Name: "Post-Quantum Encryption", Tier: "advanced", Status: "planned", Notes: "depends on backend support"},
		{Name: "Threat Protection", Tier: "advanced", Status: "planned", Notes: "DNS filtering module"},
		{Name: "Meshnet", Tier: "advanced", Status: "planned", Notes: "peer overlay service"},
		{Name: "SmartDNS", Tier: "advanced", Status: "planned", Notes: "split DNS profile"},
		{Name: "Dynamic Port Selection", Tier: "advanced", Status: "planned", Notes: "adaptive fallback ports"},
	}
}
