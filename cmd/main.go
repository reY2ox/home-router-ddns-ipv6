package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourname/ddns/internal/config"
	"github.com/yourname/ddns/internal/dns"
	"github.com/yourname/ddns/internal/logger"
	"github.com/yourname/ddns/internal/ssh"
)

func main() {
	fmt.Println("1. Loading config...")
	cfg, err := config.Load("configs/.env")
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}
	fmt.Println("2. Config loaded")

	logger.Init(cfg.LogLevel)
	fmt.Println("3. Logger initialized")
	logger.Log.Info("DDNS service starting...")
	fmt.Println("4. Starting SSH connection...")

	sshClient, err := ssh.NewClient(cfg.Router)
	if err != nil {
		fmt.Println("SSH connection failed:", err)
		logger.Log.Fatalf("Failed to connect to router: %v", err)
	}
	defer sshClient.Close()
	logger.Log.Infof("Connected to router %s", cfg.Router.Host)

	fmt.Println("5. Creating DNS provider...")
	dnsProvider, err := dns.NewProvider(cfg.DNS)
	if err != nil {
		logger.Log.Fatalf("Failed to initialize DNS provider: %v", err)
	}
	logger.Log.Infof("Using DNS provider: %s", dnsProvider.Name())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go run(ctx, sshClient, dnsProvider, cfg.NetworkInterface, cfg.CheckInterval)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Log.Info("Shutting down...")
	cancel()
	time.Sleep(2 * time.Second)
}

func run(ctx context.Context, sshClient *ssh.Client, dnsProvider dns.Provider, iface string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	updateDNS(ctx, sshClient, dnsProvider, iface)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			updateDNS(ctx, sshClient, dnsProvider, iface)
		}
	}
}

func updateDNS(ctx context.Context, sshClient *ssh.Client, dnsProvider dns.Provider, iface string) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	ipv6, err := sshClient.GetIPv6Address(iface)
	if err != nil {
		logger.Log.Errorf("Failed to get IPv6 address: %v", err)
		return
	}

	logger.Log.Infof("Current IPv6: %s", ipv6)

	if err := dnsProvider.UpdateIPv6Record(ipv6); err != nil {
		logger.Log.Errorf("Failed to update DNS: %v", err)
		return
	}
}
