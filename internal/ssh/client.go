package ssh

import (
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"

	"github.com/yourname/ddns/internal/config"
	"github.com/yourname/ddns/internal/logger"

	"golang.org/x/crypto/ssh"
)

type Client struct {
	client *ssh.Client
	cfg    config.RouterConfig
}

func NewClient(cfg config.RouterConfig) (*Client, error) {
	c := &Client{cfg: cfg}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Client) connect() error {
	var authMethods []ssh.AuthMethod

	if c.cfg.Password != "" {
		authMethods = append(authMethods, ssh.Password(c.cfg.Password))
	}

	if c.cfg.KeyPath != "" {
		keyPath := expandHome(c.cfg.KeyPath)
		signer, err := loadKey(keyPath)
		if err == nil {
			authMethods = append(authMethods, ssh.PublicKeys(signer))
		}
	}

	if len(authMethods) == 0 {
		return fmt.Errorf("no auth method available")
	}

	config := &ssh.ClientConfig{
		User:            c.cfg.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", addr, err)
	}

	c.client = client
	return nil
}

func (c *Client) GetIPv6Address(iface string) (string, error) {
	session, err := c.client.NewSession()
	if err != nil {
		if reconnErr := c.reconnect(); reconnErr != nil {
			return "", fmt.Errorf("failed to create session and reconnect: %w", err)
		}
		session, err = c.client.NewSession()
		if err != nil {
			return "", fmt.Errorf("failed to create session after reconnect: %w", err)
		}
	}
	defer session.Close()

	cmd := fmt.Sprintf("ip -6 addr show %s", iface)
	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return "", fmt.Errorf("failed to execute command: %w", err)
	}

	ipv6, err := parseIPv6FromOutput(string(output))
	if err != nil {
		return "", err
	}

	logger.Log.Debugf("Got IPv6 address: %s from interface %s", ipv6, iface)
	return ipv6, nil
}

func (c *Client) reconnect() error {
	if c.client != nil {
		c.client.Close()
	}
	return c.connect()
}

func (c *Client) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

func parseIPv6FromOutput(output string) (string, error) {
	re := regexp.MustCompile(`inet6 ([a-f0-9:]+/[0-9]+)`)
	matches := re.FindAllStringSubmatch(output, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		addr := match[1]
		if !strings.HasPrefix(addr, "fe80") && !strings.HasPrefix(addr, "::1") {
			ipv6 := strings.Split(addr, "/")[0]
			if net.ParseIP(ipv6) != nil {
				return ipv6, nil
			}
		}
	}

	return "", fmt.Errorf("no valid global IPv6 address found")
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home := os.Getenv("HOME")
		if home != "" {
			return strings.Replace(path, "~/", home+"/", 1)
		}
	}
	return path
}

func loadKey(path string) (ssh.Signer, error) {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(keyData)
	if err != nil {
		return nil, err
	}

	return signer, nil
}
