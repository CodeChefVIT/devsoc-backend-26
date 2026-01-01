package dto

type Log struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Body      interface{} `json:"body"`
	CreatedBy *string     `json:"created_by"`
	CreatedAt string      `json:"created_at"`
}
