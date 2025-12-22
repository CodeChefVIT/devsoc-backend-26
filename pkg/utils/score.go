package utils

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/google/uuid"
)

func ToScoreResponse(score sqlc.Score) dto.ScoreResponse {
	var id uuid.UUID
	if score.ID.Valid {
		id = score.ID.Bytes
	}

	return dto.ScoreResponse{
		ID:             id,
		TeamName:       score.TeamName,
		Round:          score.Round,
		Design:         score.Design,
		Implementation: score.Implementation,
		Presentation:   score.Presentation,
		Panel:          score.Panel,
	}
}
