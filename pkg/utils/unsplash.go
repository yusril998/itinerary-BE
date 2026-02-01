package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type UnsplashConfig struct {
	AccessKey string
}

func NewUnsplashConfig(accessKey string) *UnsplashConfig {
	return &UnsplashConfig{AccessKey: accessKey}
}

func (c *UnsplashConfig) SearchPhoto(query string) (string, error) {
	if c.AccessKey == "" {
		return "", fmt.Errorf("unsplash access key is empty")
	}
	endpoint := "https://api.unsplash.com/search/photos"
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("query", query)
	q.Set("per_page", "1")
	q.Set("client_id", c.AccessKey)
	u.RawQuery = q.Encode()

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Results []struct {
			Urls struct {
				Regular string `json:"regular"`
			} `json:"urls"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Results) > 0 {
		return result.Results[0].Urls.Regular, nil
	}
	return "", nil
}
