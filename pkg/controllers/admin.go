package controllers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)


func GetIdeasByTrack(c echo.Context) error {
	ctx := c.Request().Context()
	search := c.QueryParam("search")
	limit, cursorID, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	ideas, err := db.Queries.GetIdeasByTrack(ctx, sqlc.GetIdeasByTrackParams{
		Column1: search,
		Column2: cursorID,
		Column3: int32(limit),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	nextCursor := utils.GetNextCursor(ideas)
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "ideas fetched successfully",
		Data: map[string]interface{}{
			"ideas":       ideas,
			"next_cursor": nextCursor, // just to check cursor pagination
		},
	})
}

func GetAllIdeas(c echo.Context)error{
	ctx := c.Request().Context()
	limit, cursor, e := utils.ParseLimitAndCursor(c, 10)
	if e!=nil{
		return c.JSON(http.StatusBadRequest,&models.Response{
			Status: "fail",
			Message: e.Error(),
		})
	}
	idea, err := db.Queries.GetAllIdeas(ctx, sqlc.GetAllIdeasParams{
		Column1: cursor,
		Limit:limit,
	})
	if err!=nil{
		return c.JSON(http.StatusInternalServerError,&models.Response{
			Status: "error",
			Message:err.Error(),
		})
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:"success",
		Data:idea,
	})
}


func GetLeaderBoard(c echo.Context) error {
	ctx := c.Request().Context()

	name := c.QueryParam("name")
	limit, cursor, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	var cursorTotal pgtype.Int8
	if ct := c.QueryParam("cursor_total"); ct != "" {
		if v, err := strconv.ParseInt(ct, 10, 64); err == nil {
			cursorTotal = pgtype.Int8{
				Int64: v,
				Valid: true,
			}
		} else {
			cursorTotal = pgtype.Int8{Valid: false}
		}
	} else {
		cursorTotal = pgtype.Int8{Valid: false}
	}
	if !cursor.Valid {
		cursor = pgtype.UUID{Valid: false}
	}
	var nameParam pgtype.Text
	if name != "" {
    nameParam = pgtype.Text{
        String: name,
        Valid:  true,
    }
	} else {
		nameParam = pgtype.Text{Valid: false}
	}

	rows, err := db.Queries.GetLeaderboard(ctx, sqlc.GetLeaderboardParams{
		Limit:        limit,
		CursorTeamID: cursor,
		CursorTotal:  cursorTotal,
		Name:         nameParam,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "failed to fetch leaderboard",
			Data: map[string]string{
				"error": err.Error(),
			},
		})
	}
	leaderboard := []models.TeamLeaderboard{}
	teamIndex := make(map[string]int)

	var nextCursorTeam pgtype.UUID
	var nextCursorTotal int64

	for _, row := range rows {
		teamID := row.TeamID.String()
		idx, exists := teamIndex[teamID]

		if !exists {
        leaderboard = append(leaderboard, models.TeamLeaderboard{
            TeamID:       row.TeamID,
            TeamName:     row.TeamName,
            Rounds:       []models.Round{},
            OverallTotal: int(row.OverallTotal),
        })
        idx = len(leaderboard) - 1
        teamIndex[teamID] = idx
    }

		leaderboard[idx].Rounds = append(
			leaderboard[idx].Rounds,
			models.Round{
				Round:          int(row.Round),
				Design:         int(row.Design),
				Implementation: int(row.Implementation),
				Presentation:   int(row.Presentation),
				RoundTotal:     int(row.RoundTotal),
			},
		)

		nextCursorTeam = row.TeamID
		nextCursorTotal = row.OverallTotal
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Leaderboard fetched successfully",
		Data: map[string]interface{}{
			"leaderboard": leaderboard,
			"next_cursor": map[string]interface{}{
				"team_id":     nextCursorTeam,
				"total_score": nextCursorTotal,
			},
		},
	})
}


func GetAllUsers(ec echo.Context) error {
	ctx := ec.Request().Context()

	nameParam := ec.QueryParam("name")
	genderParam := ec.QueryParam("gender")
	limit, cursorUUID, err := utils.ParseLimitAndCursor(ec, 20)
	if err != nil {
		return ec.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: "Invalid uuid or limit",
		})
	}

	namePg := pgtype.Text{
		String: nameParam,
		Valid:  nameParam != "",
	}

	users, err := db.Queries.GetAllUsers(ctx, sqlc.GetAllUsersParams{
		Limit:   int32(limit),
		ID:      cursorUUID,
		Column1: namePg,
		Column4: genderParam,
	})
	if err != nil {
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Status: "success",
		Data: map[string]interface{}{
			"users": users,
		},
	})
}

func GetUserByEmail(ec echo.Context) error {
	email := ec.Param("email")
	ctx := ec.Request().Context()
	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ec.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: err.Error(),
			})
		}
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "User fetched",
		Data: map[string]interface{}{
			"user": user,
		},
	})
}

func GetUsersByGender(ec echo.Context) error{
	gender :=ec.Param("gender")
	ctx:=ec.Request().Context()
	if(gender!="M" ||  gender!="F"||  gender!="O"){
		return ec.JSON(http.StatusBadRequest,&models.Response{
			Status: "fail",
			Message : "Gender should be M ,F or O",

		})}

		users,err:=db.Queries.GetUsersByGender(ctx,gender)
  if (err!=nil){
			return ec.JSON(http.StatusInternalServerError,&models.Response{
				Status: "fail",
				Message: err.Error(),

			})
		}

		return ec.JSON(http.StatusOK,&models.Response{
			Status: "success",
			Message: "Users fetched successfully",
			Data: map[string]interface{}{
				"users": users,

			},


		})




}
func GetTeamLeaderByID(c echo.Context) error {
    ctx := c.Request().Context()

    teamIDStr := c.Param("id")

    parsedID, err := uuid.Parse(teamIDStr)
    if err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "invalid team id",
        })
    }

   
    user, err := db.Queries.GetTeamLeaderByID(ctx, parsedID.String())
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to fetch team leader",
        })
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status:  "success",
        Message: "team leader fetched successfully",
        Data: map[string]interface{}{
            "user": user,
        },
    })
}
func GetTeamsByTrack(c echo.Context)error{
   trackParam:=c.Param("track")

	track := strings.ToLower(trackParam)

	teams,err := db.Queries.GetTeamByCode(c.Request().Context(),track)

	if err!=nil{
		return c.JSON(http.StatusInternalServerError,&models.Response {
			Status : "fail",
			Message: err.Error(),

		})

	}

	return c.JSON(http.StatusOK,&models.Response{
		Status:"succes",
		Message : "Teams fetched successfully by track",
		Data: map[string]interface {}{
			"teams": teams,

		},

	})

	 
	



}






