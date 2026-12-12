package network

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

func SetTimeout(timeout time.Duration) {
	client.Timeout = timeout
}

func Get(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		var details struct {
			Reason string `json:"reason"`
		}
		json.Unmarshal(body, &details)
		if details.Reason != "" {
			return nil, fmt.Errorf("server answered %s: %s", resp.Status, details.Reason)
		}
		return nil, fmt.Errorf("server answered %s", resp.Status)
	}
	return body, nil
}

func GetJSON(url string, target any) error {
	body, err := Get(url)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}
