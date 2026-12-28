package httpdto

import "time"

type Health struct {
	Status    string            `json:"status"`
	Version   string            `json:"version,omitempty"`
	Uptime    int64             `json:"uptime_seconds"`
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks,omitempty"`
}
