package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"vpnflexx-linux-fork/internal/features"
	"vpnflexx-linux-fork/internal/security"
	"vpnflexx-linux-fork/internal/vpn"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "import":
		if err := importCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "features":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(features.Catalog())
	case "render-killswitch":
		if err := renderKillSwitchCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println("vpnflexx <command>")
	fmt.Println("commands: import | features | render-killswitch")
}

func importCmd(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	file := fs.String("file", "", "Path to text file with VPN links")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("-file is required")
	}
	b, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	parsed, err := vpn.ParseText(string(b))
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(parsed)
}

func renderKillSwitchCmd(args []string) error {
	fs := flag.NewFlagSet("render-killswitch", flag.ContinueOnError)
	vpnIf := fs.String("vpn-if", "tun0", "VPN interface name")
	allowLAN := fs.Bool("allow-lan", true, "Allow private LAN ranges")
	blockIPv6 := fs.Bool("block-ipv6", true, "Block IPv6 egress to avoid leaks")
	apps := fs.String("direct-apps", "", "Comma-separated apps for split tunneling notes")
	dns := fs.String("dns", "1.1.1.1,9.9.9.9", "Comma-separated DNS resolvers through VPN")
	if err := fs.Parse(args); err != nil {
		return err
	}

	policy := security.Policy{
		VPNInterface:      *vpnIf,
		AllowLAN:          *allowLAN,
		BlockIPv6:         *blockIPv6,
		AllowedDirectApps: splitCSV(*apps),
		DNSResolvers:      splitCSV(*dns),
	}
	rules, err := security.BuildNFTablesRules(policy)
	if err != nil {
		return err
	}
	fmt.Print(rules)
	return nil
}

func splitCSV(in string) []string {
	if strings.TrimSpace(in) == "" {
		return nil
	}
	parts := strings.Split(in, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
