package utils

import (
	"context"
	"errors"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/jackc/pgx/v5/pgtype"
	//"fmt"

)

var (
	ErrInvalidTeamID    = errors.New("invalid team id")
	ErrInvalidRound     = errors.New("invalid round number")
	ErrTeamNotFound     = errors.New("team does not exist")
	ErrTeamNotQualified = errors.New("team has not qualified for the round")
)

func ValidateTeamAndRound(
	ctx context.Context,
	teamID string,
	round *int32,
) (pgtype.UUID, error) {

	if teamID == "" {
		return pgtype.UUID{}, ErrInvalidTeamID
	}

	if round == nil || *round > 0 {
		//fmt.Println("Round: ", *round)
		return pgtype.UUID{}, ErrInvalidRound
		
	}

	var teamUUID pgtype.UUID
	if err := teamUUID.Scan(teamID); err != nil {
		return pgtype.UUID{}, ErrInvalidTeamID
	}

	team, err := db.Queries.GetTeamById(ctx, teamUUID)
	if err != nil {
		return pgtype.UUID{}, ErrTeamNotFound
	}

	if team.RoundQualified == nil || *team.RoundQualified < *round {
		return pgtype.UUID{}, ErrTeamNotQualified
	}

	return teamUUID, nil
}
