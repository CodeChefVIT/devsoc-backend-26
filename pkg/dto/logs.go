package dto

import "time"

type Log struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Body      interface{} `json:"body"`
	CreatedBy *string     `json:"created_by"`
	CreatedAt time.Time   `json:"created_at"`
}
