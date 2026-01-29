package controllers

import (
	"fmt"
	"net/http"

	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	
)

// This function is to generate a pointer for round qualified
// This is happening because our schema contains nullable round
// -> I ain't fixing allat I'm just doing this workaround 🙏🙏
func ptrInt32(v int32) *int32 {
	return &v
}

func CreateTeam(c echo.Context) error {
	var req dto.CreateTeamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": err.Error(),
		})
	}
	    user, ok := c.Get("user").(sqlc.User)
		fmt.Print(user)
		if !ok {
			return c.JSON(http.StatusUnauthorized, echo.Map{
			"error": "User not found",
		})
		}
		if user.TeamID.Valid{
			return c.JSON(http.StatusUnauthorized, echo.Map{
			"error": "User already in team",
		})
		}

	var team sqlc.Team
	var err error

	for attempts := 0; attempts < 5; attempts++ {
		code, genErr := utils.GenerateTeamCode(6)
		if genErr != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"error": "failed to generate team code",
			})
		}

		team, err = db.Queries.CreateTeam(c.Request().Context(), sqlc.CreateTeamParams{
			ID: pgtype.UUID{
				Bytes: uuid.New(),
				Valid: true,
			},
			Name:           req.Name,
			TeamSize:       1,
			RoundQualified: ptrInt32(0),
			Code:           code,
			IsBanned:       false,
			TotalScore:     0,
		})

		if err == nil {
			break
		}
	}
   err = db.Queries.MakeLeader(c.Request().Context(), sqlc.MakeLeaderParams{
		TeamID: team.ID,
		Email:  user.Email,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to promote user to leader",
		})
	}
	accessToken, err := utils.CreateJWT( user.ID.String(), "leader", user.Email, "access", time.Hour,)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to update token",
		})
	}

	c.SetCookie(utils.AccessCookie(accessToken))

	return c.JSON(http.StatusCreated, echo.Map{
		"name": team.Name,
		"code": team.Code,
	})
}

func GetTeam(c echo.Context) error {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": err.Error(),
		})
	}

	team, err := db.Queries.GetTeamById(
		c.Request().Context(),
		pgtype.UUID{Bytes: uid, Valid: true},
	)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, team)
}

func GetAllTeams(c echo.Context) error {
	teams, err := db.Queries.GetAllTeams(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"teams": teams,
		"count": len(teams),
	})
}

func UpdateTeam(c echo.Context) error {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": err.Error(),
		})
	}

	id := pgtype.UUID{Bytes: uid, Valid: true}

	existing, err := db.Queries.GetTeamById(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": err.Error(),
		})
	}

	var req dto.UpdateTeamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": err.Error(),
		})
	}

	name := existing.Name
	if req.Name != nil {
		name = *req.Name
	}

	teamSize := existing.TeamSize
	if req.TeamSize != nil {
		teamSize = *req.TeamSize
	}

	round := existing.RoundQualified
	if req.RoundQualified != nil {
		round = ptrInt32(*req.RoundQualified)
	}

	err = db.Queries.UpdateTeam(c.Request().Context(), sqlc.UpdateTeamParams{
		ID:             id,
		Name:           name,
		TeamSize:       teamSize,
		RoundQualified: round,
		IsBanned:       existing.IsBanned,
		TotalScore:     existing.TotalScore,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "team updated",
	})
}

func ToggleTeamBan(c echo.Context) error {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": err.Error(),
		})
	}

	id := pgtype.UUID{Bytes: uid, Valid: true}

	existing, err := db.Queries.GetTeamById(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": err.Error(),
		})
	}

	newBanStatus := !existing.IsBanned

	err = db.Queries.UpdateTeam(c.Request().Context(), sqlc.UpdateTeamParams{
		ID:             id,
		Name:           existing.Name,
		TeamSize:       existing.TeamSize,
		RoundQualified: existing.RoundQualified,
		IsBanned:       newBanStatus,
		TotalScore:     existing.TotalScore,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message":   "team ban status toggled",
		"is_banned": newBanStatus,
	})
}
