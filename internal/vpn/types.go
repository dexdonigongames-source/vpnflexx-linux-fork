package vpn

type Config struct {
	Protocol string            `json:"protocol"`
	Host     string            `json:"host"`
	Port     int               `json:"port"`
	UserInfo string            `json:"userinfo,omitempty"`
	Params   map[string]string `json:"params"`
	Name     string            `json:"name"`
	Raw      string            `json:"raw"`
}

func (c Config) Endpoint() string {
	return c.Host + ":" + itoa(c.Port)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	buf := make([]byte, 0, 12)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	if neg {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}
