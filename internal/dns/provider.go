package dns

import (
	"fmt"

	"github.com/yourname/ddns/internal/config"
)

type Provider interface {
	UpdateIPv6Record(ipv6 string) error
	Name() string
}

func NewProvider(cfg config.DNSConfig) (Provider, error) {
	switch cfg.Provider {
	case "tencent":
		return NewTencentProvider(cfg.Tencent), nil
	case "cloudflare":
		return NewCloudflareProvider(cfg.Cloudflare), nil
	default:
		return nil, fmt.Errorf("unsupported DNS provider: %s", cfg.Provider)
	}
}
