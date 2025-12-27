package models

type PanelMember struct {
    Name    string   `json:"name"`
    Domains []string `json:"domains"`
}

type Panel struct {
    Members []PanelMember `json:"members"`
}