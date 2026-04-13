package dns

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/yourname/ddns/internal/config"
	"github.com/yourname/ddns/internal/logger"
)

type CloudflareProvider struct {
	cfg config.CloudflareConfig
}

func NewCloudflareProvider(cfg config.CloudflareConfig) *CloudflareProvider {
	return &CloudflareProvider{cfg: cfg}
}

func (p *CloudflareProvider) Name() string {
	return "cloudflare"
}

func (p *CloudflareProvider) UpdateIPv6Record(ipv6 string) error {
	if p.cfg.APIToken == "" || p.cfg.ZoneID == "" || p.cfg.RecordName == "" {
		return fmt.Errorf("cloudflare config incomplete")
	}

	recordID, err := p.getRecordID()
	if err != nil {
		return fmt.Errorf("failed to get DNS record: %w", err)
	}

	err = p.updateRecord(recordID, ipv6)
	if err != nil {
		return fmt.Errorf("failed to update DNS record: %w", err)
	}

	logger.Log.Infof("Updated DNS record %s -> %s", p.cfg.RecordName, ipv6)
	return nil
}

func (p *CloudflareProvider) getRecordID() (string, error) {
	apiURL := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", p.cfg.ZoneID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+p.cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Result []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			Content string `json:"content"`
		} `json:"result"`
		Success bool `json:"success"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if !result.Success {
		var errResult struct {
			Errors []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		json.Unmarshal(body, &errResult)
		if len(errResult.Errors) > 0 {
			return "", fmt.Errorf("API error: %s", errResult.Errors[0].Message)
		}
		return "", fmt.Errorf("API error: unknown")
	}

	for _, record := range result.Result {
		if record.Name == p.cfg.RecordName && record.Type == "AAAA" {
			return record.ID, nil
		}
	}

	return "", fmt.Errorf("AAAA record not found for %s", p.cfg.RecordName)
}

func (p *CloudflareProvider) updateRecord(recordID, ipv6 string) error {
	apiURL := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s", p.cfg.ZoneID, recordID)

	data := map[string]string{
		"type":    "AAAA",
		"name":    p.cfg.RecordName,
		"content": ipv6,
	}

	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("PUT", apiURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+p.cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Success bool `json:"success"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	if !result.Success {
		var errResult struct {
			Errors []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		json.Unmarshal(body, &errResult)
		if len(errResult.Errors) > 0 {
			return fmt.Errorf("API error: %s", errResult.Errors[0].Message)
		}
		return fmt.Errorf("API error: unknown")
	}

	return nil
}
