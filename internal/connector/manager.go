package connector

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"vpnflexx-linux-fork/internal/vpn"
)

type Manager struct{}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Connect(cfg vpn.Config) (string, error) {
	switch cfg.Protocol {
	case "wireguard":
		return m.connectWireGuard(cfg)
	default:
		return "", fmt.Errorf("protocol %s is imported but direct connect is not wired yet; WireGuard connect is available now", cfg.Protocol)
	}
}

func (m *Manager) Disconnect(connectionName string) error {
	if strings.TrimSpace(connectionName) == "" {
		return fmt.Errorf("connection name is required")
	}
	cmd := exec.Command("nmcli", "connection", "down", connectionName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nmcli disconnect failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func (m *Manager) connectWireGuard(cfg vpn.Config) (string, error) {
	tmpDir, err := os.MkdirTemp("", "vpnflexx-wg-")
	if err != nil {
		return "", err
	}

	confPath := filepath.Join(tmpDir, "wg.conf")
	peerKey := cfg.Params["public_key"]
	if peerKey == "" {
		peerKey = "REPLACE_WITH_PEER_PUBLIC_KEY"
	}
	privateKey := cfg.Params["private_key"]
	if privateKey == "" {
		privateKey = "REPLACE_WITH_PRIVATE_KEY"
	}

	content := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = 10.10.0.2/32
DNS = 1.1.1.1

[Peer]
PublicKey = %s
Endpoint = %s:%d
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
`, privateKey, peerKey, cfg.Host, cfg.Port)

	if err := os.WriteFile(confPath, []byte(content), 0o600); err != nil {
		return "", err
	}

	name := sanitizeName(cfg.Name)
	importCmd := exec.Command("nmcli", "connection", "import", "type", "wireguard", "file", confPath)
	if out, err := importCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("nmcli import failed: %s", strings.TrimSpace(string(out)))
	}

	modifyCmd := exec.Command("nmcli", "connection", "modify", name, "connection.id", name)
	_, _ = modifyCmd.CombinedOutput()

	upCmd := exec.Command("nmcli", "connection", "up", name)
	out, err := upCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("nmcli up failed: %s", strings.TrimSpace(string(out)))
	}

	return name, nil
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "vpnflexx-wireguard"
	}
	name = strings.ReplaceAll(name, " ", "-")
	return name
}
