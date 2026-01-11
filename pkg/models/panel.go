package models
//ive edited this file yogesh, if anything needs changes, btadena
type PanelMember struct {
	Name    string   `json:"name"`
	Domains []string `json:"domains"`
}

type Panel struct {
	Members []PanelMember `json:"members"`
}
