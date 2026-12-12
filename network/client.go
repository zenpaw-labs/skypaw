package network

import (
	"net/http"
	"time"
)

func SetTimeout(timeout time.Duration) {
	http.DefaultClient.Timeout = timeout
}
