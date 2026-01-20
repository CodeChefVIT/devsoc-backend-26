package dto

import "time"

type Log struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Method    string      `json:"method"`
	URL       string      `json:"url"`
	IPAddress string      `json:"ip_address"`
	UserAgent string      `json:"user_agent"`
	Body      interface{} `json:"body"`
	CreatedBy *string     `json:"created_by"`
	CreatedAt time.Time   `json:"created_at"`
}
