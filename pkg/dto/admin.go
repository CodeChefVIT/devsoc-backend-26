package dto

type IncrementTeamRound struct {
	TeamIDs []string `json:"team_ids" validate:"required"`
}
