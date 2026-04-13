package dns

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yourname/ddns/internal/config"
	"github.com/yourname/ddns/internal/logger"
)

type TencentProvider struct {
	cfg config.TencentConfig
}

func NewTencentProvider(cfg config.TencentConfig) *TencentProvider {
	return &TencentProvider{cfg: cfg}
}

func (p *TencentProvider) Name() string {
	return "tencent"
}

func (p *TencentProvider) UpdateIPv6Record(ipv6 string) error {
	if p.cfg.SecretId == "" || p.cfg.SecretKey == "" || p.cfg.Domain == "" || p.cfg.SubDomain == "" {
		return fmt.Errorf("tencent config incomplete")
	}

	recordID, err := p.getRecordID()
	if err != nil {
		logger.Log.Warnf("Record not found, creating new one: %v", err)
		_, err = p.createRecord(ipv6)
		if err != nil {
			return fmt.Errorf("failed to create DNS record: %w", err)
		}
		logger.Log.Infof("Created new DNS record %s.%s -> %s", p.cfg.SubDomain, p.cfg.Domain, ipv6)
		return nil
	}

	err = p.updateRecord(recordID, ipv6)
	if err != nil {
		return fmt.Errorf("failed to update DNS record: %w", err)
	}

	logger.Log.Infof("Updated DNS record %s.%s -> %s", p.cfg.SubDomain, p.cfg.Domain, ipv6)
	return nil
}

func (p *TencentProvider) getRecordID() (string, error) {
	apiURL := "https://dnsapi.cn/Record.List"
	data := url.Values{}
	data.Set("login_token", fmt.Sprintf("%s,%s", p.cfg.SecretId, p.cfg.SecretKey))
	data.Set("domain", p.cfg.Domain)
	data.Set("sub_domain", p.cfg.SubDomain)
	data.Set("record_type", "AAAA")

	resp, err := p.doRequest(apiURL, data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Status struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"status"`
		Records []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"records"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Status.Code != "1" {
		if strings.Contains(result.Status.Code, "10") || strings.Contains(result.Status.Message, "no records") {
			return "", fmt.Errorf("record not found")
		}
		return "", fmt.Errorf("API error: %s - %s", result.Status.Code, result.Status.Message)
	}

	for _, record := range result.Records {
		if record.Type == "AAAA" {
			return record.ID, nil
		}
	}

	return "", fmt.Errorf("AAAA record not found")
}

func (p *TencentProvider) createRecord(ipv6 string) (string, error) {
	apiURL := "https://dnsapi.cn/Record.Create"
	data := url.Values{}
	data.Set("login_token", fmt.Sprintf("%s,%s", p.cfg.SecretId, p.cfg.SecretKey))
	data.Set("domain", p.cfg.Domain)
	data.Set("sub_domain", p.cfg.SubDomain)
	data.Set("record_type", "AAAA")
	data.Set("record_line", "默认")
	data.Set("value", ipv6)

	resp, err := p.doRequest(apiURL, data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Status struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"status"`
		Record struct {
			ID string `json:"id"`
		} `json:"record"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Status.Code != "1" {
		return "", fmt.Errorf("API error: %s - %s", result.Status.Code, result.Status.Message)
	}

	return result.Record.ID, nil
}

func (p *TencentProvider) updateRecord(recordID, ipv6 string) error {
	apiURL := "https://dnsapi.cn/Record.Modify"
	data := url.Values{}
	data.Set("login_token", fmt.Sprintf("%s,%s", p.cfg.SecretId, p.cfg.SecretKey))
	data.Set("domain", p.cfg.Domain)
	data.Set("sub_domain", p.cfg.SubDomain)
	data.Set("record_type", "AAAA")
	data.Set("record_line", "默认")
	data.Set("value", ipv6)
	data.Set("record_id", recordID)

	resp, err := p.doRequest(apiURL, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Status struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"status"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	if result.Status.Code != "1" {
		return fmt.Errorf("API error: %s - %s", result.Status.Code, result.Status.Message)
	}

	return nil
}

func (p *TencentProvider) doRequest(apiURL string, data url.Values) (*http.Response, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.PostForm(apiURL, data)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	return resp, nil
}
