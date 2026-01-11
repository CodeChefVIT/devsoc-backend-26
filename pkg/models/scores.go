package models

type Round struct {
	Round          int `json:"round"`
	Design         int `json:"design"`
	Implementation int `json:"implementation"`
	Presentation   int `json:"presentation"`
	RoundTotal     int `json:"round_total"`
}

type TeamLeaderboard struct {
	TeamCode     string  `json:"team_code"`
	TeamName     string  `json:"team_name"`
	Rounds       []Round `json:"rounds"`
	OverallTotal int     `json:"overall_total"`
}
