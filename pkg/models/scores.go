package models

import "github.com/jackc/pgx/v5/pgtype"

type Round struct {
	Round          int `json:"round"`
	Design         int `json:"design"`
	Implementation int `json:"implementation"`
	Presentation   int `json:"presentation"`
	RoundTotal     int `json:"round_total"`
}

type TeamLeaderboard struct {
	TeamID       pgtype.UUID `json:"team_id"`
	TeamName     string  `json:"team_name"`
	Rounds       []Round `json:"rounds"`
	OverallTotal int     `json:"overall_total"`
}