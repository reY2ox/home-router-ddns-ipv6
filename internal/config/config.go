package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	LogLevel         string
	CheckInterval    time.Duration
	Router           RouterConfig
	NetworkInterface string
	DNS              DNSConfig
}

type RouterConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	KeyPath  string
}

type DNSConfig struct {
	Provider   string
	Tencent    TencentConfig
	Cloudflare CloudflareConfig
}

type TencentConfig struct {
	SecretId  string
	SecretKey string
	Domain    string
	SubDomain string
	Region    string
}

type CloudflareConfig struct {
	APIToken   string
	ZoneID     string
	RecordName string
}

func Load(path string) (*Config, error) {
	godotenv.Load(path)

	interval := os.Getenv("CHECK_INTERVAL")
	if interval == "" {
		interval = "5m"
	}

	cfg := &Config{
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		CheckInterval:    parseDuration(interval),
		NetworkInterface: getEnv("NETWORK_INTERFACE", "ppp0"),
		Router: RouterConfig{
			Host:     getEnv("ROUTER_HOST", "192.168.1.1"),
			Port:     parseInt(getEnv("ROUTER_PORT", "22")),
			Username: getEnv("ROUTER_USERNAME", "admin"),
			Password: getEnv("ROUTER_PASSWORD", ""),
			KeyPath:  getEnv("ROUTER_KEY_PATH", ""),
		},
		DNS: DNSConfig{
			Provider: getEnv("DNS_PROVIDER", "cloudflare"),
			Tencent: TencentConfig{
				SecretId:  getEnv("TENCENT_SECRETID", ""),
				SecretKey: getEnv("TENCENT_SECRETKEY", ""),
				Domain:    getEnv("TENCENT_DOMAIN", ""),
				SubDomain: getEnv("TENCENT_SUBDOMAIN", ""),
				Region:    getEnv("TENCENT_REGION", "ap-guangzhou"),
			},
			Cloudflare: CloudflareConfig{
				APIToken:   getEnv("CLOUDFLARE_API_TOKEN", ""),
				ZoneID:     getEnv("CLOUDFLARE_ZONE_ID", ""),
				RecordName: getEnv("CLOUDFLARE_RECORD_NAME", ""),
			},
		},
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func parseInt(s string) int {
	var v int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			v = v*10 + int(c-'0')
		}
	}
	return v
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 5 * time.Minute
	}
	return d
}
