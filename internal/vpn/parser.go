package vpn

import (
	"bufio"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

var supportedProtocols = map[string]struct{}{
	"wireguard": {},
	"vless":     {},
	"vmess":     {},
	"trojan":    {},
	"ss":        {},
	"socks":     {},
	"socks5":    {},
}

func ParseLink(link string) (Config, error) {
	line := strings.TrimSpace(link)
	u, err := url.Parse(line)
	if err != nil {
		return Config{}, fmt.Errorf("parse url: %w", err)
	}
	protocol := strings.ToLower(u.Scheme)
	if _, ok := supportedProtocols[protocol]; !ok {
		return Config{}, fmt.Errorf("unsupported protocol: %s", protocol)
	}
	if u.Hostname() == "" || u.Port() == "" {
		return Config{}, fmt.Errorf("missing host/port: %s", line)
	}

	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return Config{}, fmt.Errorf("invalid port: %s", u.Port())
	}

	params := map[string]string{}
	for k, vals := range u.Query() {
		if len(vals) > 0 {
			params[k] = vals[0]
		}
	}
	name := u.Fragment
	if name == "" {
		name = strings.ToUpper(protocol) + " " + u.Hostname()
	}

	userinfo := ""
	if u.User != nil {
		userinfo = u.User.Username()
	}

	return Config{
		Protocol: protocol,
		Host:     u.Hostname(),
		Port:     port,
		UserInfo: userinfo,
		Params:   params,
		Name:     name,
		Raw:      line,
	}, nil
}

func ParseText(input string) ([]Config, error) {
	var out []Config
	s := bufio.NewScanner(strings.NewReader(input))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "://") {
			continue
		}
		cfg, err := ParseLink(line)
		if err != nil {
			return nil, err
		}
		out = append(out, cfg)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
