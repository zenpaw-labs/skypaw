package network

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

var ErrNoData = errors.New("server returned no data")

type StatusError struct {
	Details string
}

func (e StatusError) Error() string {
	return "server answered " + e.Details
}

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
			return nil, StatusError{resp.Status + ": " + details.Reason}
		}
		return nil, StatusError{resp.Status}
	}
	return body, nil
}

func GetJSON(url string, target any) error {
	body, err := Get(url)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("%w: %w", ErrNoData, err)
	}
	return nil
}
