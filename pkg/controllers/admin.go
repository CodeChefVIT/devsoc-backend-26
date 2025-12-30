package controllers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
            TeamCode: row.Code,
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

func UploadPanelsCSV(c echo.Context) error {
    file, err := c.FormFile("file")
    if err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "file not provided",
        })
    }

    src, err := file.Open()
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to open file",
            Data:    map[string]string{"error": err.Error()},
        })
    }
    defer src.Close()

    reader := csv.NewReader(src)
    rows, err := reader.ReadAll()
    if err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "invalid csv file",
            Data:    map[string]string{"error": err.Error()},
        })
    }
    // validating panel_no and members
    if len(rows) == 0 {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "empty csv",
        })
    }

    for i, row := range rows {
        if i == 0 {
            continue
        }
        if len(row) < 2 {
            return c.JSON(http.StatusBadRequest, &models.Response{
                Status:  "fail",
                Message: "invalid csv format: expected at least 2 columns",
                Data:    map[string]interface{}{"row_index": i, "row": row},
            })
        }

        no, err := strconv.Atoi(strings.TrimSpace(row[0]))
        if err != nil {
            return c.JSON(http.StatusBadRequest, &models.Response{
                Status:  "fail",
                Message: "invalid panel number",
                Data:    map[string]interface{}{"row_index": i, "value": row[0]},
            })
        }

        membersRaw := strings.Split(row[1], ";")
        var members []models.PanelMember

        for _, m := range membersRaw {
            parts := strings.Split(strings.TrimSpace(m), ":")
            if len(parts) != 2 {
                return c.JSON(http.StatusBadRequest, &models.Response{
                    Status:  "fail",
                    Message: "invalid member format; expected 'name:domain|domain'",
                    Data:    map[string]interface{}{"row_index": i, "member": m},
                })
            }

            name := strings.TrimSpace(parts[0])
            if name == "" {
                return c.JSON(http.StatusBadRequest, &models.Response{
                    Status:  "fail",
                    Message: "member name empty",
                    Data:    map[string]interface{}{"row_index": i},
                })
            }

            domainParts := strings.Split(parts[1], "|")
            domains := make([]string, 0, len(domainParts))
            for _, d := range domainParts {
                d = strings.TrimSpace(d)
                if d != "" {
                    domains = append(domains, d)
                }
            }

            if len(domains) == 0 {
                return c.JSON(http.StatusBadRequest, &models.Response{
                    Status:  "fail",
                    Message: "member must have at least one domain",
                    Data:    map[string]interface{}{"row_index": i, "name": name},
                })
            }

            members = append(members, models.PanelMember{
                Name:    name,
                Domains: domains,
            })
        }

        panel := models.Panel{Members: members}
        panelJSON, err := json.Marshal(panel)
        if err != nil {
            return c.JSON(http.StatusInternalServerError, &models.Response{
                Status:  "fail",
                Message: "json conversion failed",
                Data:    map[string]string{"error": err.Error()},
            })
        }

        if err := db.Queries.UpsertPanel(c.Request().Context(), sqlc.UpsertPanelParams{
            PanelNo:   int32(no),
            PanelJson: panelJSON,
        }); err != nil {
            return c.JSON(http.StatusInternalServerError, &models.Response{
                Status:  "fail",
                Message: "failed to upsert panel",
                Data:    map[string]string{"error": err.Error()},
            })
        }
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status:  "success",
        Message: "Panels uploaded successfully",
    })
}

func GetPanels(c echo.Context) error {
    panels, err := db.Queries.GetAllPanels(c.Request().Context())
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to fetch panels",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    var res []map[string]interface{}
    for _, p := range panels {
        var panel models.Panel
        if err := json.Unmarshal(p.PanelJson, &panel); err != nil {
            res = append(res, map[string]interface{}{
                "panel_no":   p.PanelNo,
                "panel_json": nil,
                "error":      "invalid panel_json",
            })
            continue
        }
        res = append(res, map[string]interface{}{
            "panel_no":   p.PanelNo,
            "panel_json": panel,
        })
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status: "success",
        Data:   res,
    })
}

func DeletePanel(c echo.Context) error {
    no, err := strconv.Atoi(c.Param("panel_no"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "invalid panel number",
            Data:    map[string]interface{}{"value": c.Param("panel_no")},
        })
    }

    rows, err := db.Queries.DeletePanel(c.Request().Context(), int32(no))
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to delete panel",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    if rows == 0 {
        return c.JSON(http.StatusNotFound, &models.Response{
            Status:  "fail",
            Message: "panel not found",
        })
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status:  "success",
        Message: "panel deleted",
    })
}

func AddPanelMember(c echo.Context) error {
    var req struct {
        PanelNo int      `json:"panel_no"`
        Name    string   `json:"name"`
        Domains []string `json:"domains"`
    }

    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "invalid payload",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    req.Name = strings.TrimSpace(req.Name)
    if req.PanelNo <= 0 || req.Name == "" {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "panel_no must be > 0 and name must be non-empty",
        })
    }

    dd := make([]string, 0, len(req.Domains))
    seen := make(map[string]struct{})
    for _, d := range req.Domains {
        d = strings.TrimSpace(d)
        if d == "" {
            continue
        }
        if _, ok := seen[d]; !ok {
            seen[d] = struct{}{}
            dd = append(dd, d)
        }
    }
    if len(dd) == 0 {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "domains cannot be empty",
        })
    }
    req.Domains = dd

    panelJSON, err := db.Queries.GetPanelByNo(c.Request().Context(), int32(req.PanelNo))
    if err != nil {
        return c.JSON(http.StatusNotFound, &models.Response{
            Status:  "fail",
            Message: "panel not found",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    var panel models.Panel
    if err := json.Unmarshal(panelJSON, &panel); err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "corrupted panel json",
            Data:    map[string]string{"error": err.Error()},
        })
    }
    for _, m := range panel.Members {
        if m.Name == req.Name {
            return c.JSON(http.StatusConflict, &models.Response{
                Status:  "fail",
                Message: "member already exists",
            })
        }
    }
    panel.Members = append(panel.Members, models.PanelMember{
        Name:    req.Name,
        Domains: req.Domains,
    })

    newJSON, err := json.Marshal(panel)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to encode updated panel",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    if err := db.Queries.UpdatePanelJSON(c.Request().Context(), sqlc.UpdatePanelJSONParams{
        PanelNo:   int32(req.PanelNo),
        PanelJson: newJSON,
    }); err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to persist panel update",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status:  "success",
        Message: "Panel member added",
    })
}

func DeletePanelMember(c echo.Context) error {
    var req struct {
        PanelNo int    `json:"panel_no"`
        Name    string `json:"name"`
    }
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "invalid payload",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    req.Name = strings.TrimSpace(req.Name)
    if req.PanelNo <= 0 || req.Name == "" {
        return c.JSON(http.StatusBadRequest, &models.Response{
            Status:  "fail",
            Message: "panel_no must be > 0 and name must be non-empty",
        })
    }

    panelJSON, err := db.Queries.GetPanelByNo(c.Request().Context(), int32(req.PanelNo))
    if err != nil {
        return c.JSON(http.StatusNotFound, &models.Response{
            Status:  "fail",
            Message: "panel not found",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    var panel models.Panel
    if err := json.Unmarshal(panelJSON, &panel); err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "corrupted panel json",
            Data:    map[string]string{"error": err.Error()},
        })
    }
    newMembers := make([]models.PanelMember, 0, len(panel.Members))
    found := false
    for _, m := range panel.Members {
        if m.Name == req.Name {
            found = true
            continue
        }
        newMembers = append(newMembers, m)
    }

    if !found {
        return c.JSON(http.StatusNotFound, &models.Response{
            Status:  "fail",
            Message: "member not found in panel",
            Data:    map[string]interface{}{"panel_no": req.PanelNo, "name": req.Name},
        })
    }

    panel.Members = newMembers
    newJSON, err := json.Marshal(panel)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to encode updated panel",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    if err := db.Queries.UpdatePanelJSON(c.Request().Context(), sqlc.UpdatePanelJSONParams{
        PanelNo:   int32(req.PanelNo),
        PanelJson: newJSON,
    }); err != nil {
        return c.JSON(http.StatusInternalServerError, &models.Response{
            Status:  "fail",
            Message: "failed to persist panel update",
            Data:    map[string]string{"error": err.Error()},
        })
    }

    return c.JSON(http.StatusOK, &models.Response{
        Status:  "success",
        Message: "Panel member deleted",
    })
}
func GetAllUsers(ec echo.Context) error {
	ctx := ec.Request().Context()
	limitParam := ec.QueryParam("limit")
	cursor := ec.QueryParam("cursor")
	name := ec.QueryParam("name")
	gender := ec.QueryParam("gender")

	limit := 20 // default limit
	if limitParam != "" {
		lt, err := strconv.Atoi(limitParam)
		if err != nil || lt <= 0 {
			return ec.JSON(http.StatusBadRequest, &models.Response{
				Status:  "fail",
				Message: "limit must be a valid positive integer",
			})
		}
		limit = lt
	}

	var cursorUUID pgtype.UUID
	if cursor == "" {
		cursorUUID = pgtype.UUID{Valid: false}
	} else {
		if err := cursorUUID.Scan(cursor); err != nil {
			return ec.JSON(http.StatusBadRequest, &models.Response{
				Status:  "fail",
				Message: "Invalid UUID for cursor",
			})
		}
	}

	users, err := db.Queries.GetAllUsers(ctx, sqlc.GetAllUsersParams{
		Column1: name,
		Column2: cursorUUID,
		Limit:   int32(limit),
		Column4: gender,
	})
	if err != nil {
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	nextCursor := utils.GetNextUserCursor(users)

	var nextCursorStr string
	if nextCursor.Valid {
		nextCursorStr = nextCursor.String()
	} else {
		nextCursorStr = ""
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Users fetched successfully",
		Data: map[string]interface{}{
			"users":       users,
			"next_cursor": nextCursorStr,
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
	if(gender!="M" &&   gender!="F"&&   gender!="O"){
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

func GetTeamAdmin(c echo.Context) error {
	ctx := c.Request().Context()
	teamIDStr := c.Param("id")
	
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: "Invalid team ID format",
		})
	}

	// Get team by ID
	team, err := db.Queries.GetTeamById(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: "Team not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "Failed to fetch team",
		})
	}
	teampgUUID := pgtype.UUID{
	Bytes: teamID,
	Valid: true,
}

	// Get team members (users) by team ID
	teamMembers, err := db.Queries.GetUsersByTeamId(ctx,	teampgUUID )
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "Failed to fetch team members",
		})
	}

	// Get idea by team ID
	idea, err := db.Queries.GetIdeaByTeamID(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		// Idea might not exist, that's okay
		if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Status:  "fail",
				Message: "Failed to fetch idea",
			})
		}
		// Set empty idea if not found
		idea = sqlc.GetIdeaByTeamIDRow{}
	}

	// Get scores by team ID
	scores, err := db.Queries.GetScoresByTeam(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		// Scores might not exist, that's okay
		if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Status:  "fail",
				Message: "Failed to fetch scores",
			})
		}
		// Set empty scores if not found
		scores = []sqlc.Score{}
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Team fetched successfully",
		Data: map[string]interface{}{
			"team":         team,
			"team_members": teamMembers,
			"idea":         idea,
			"scores":       scores,
		},
	})
}
// The UUID not team code 
func GetTeamLeaderByID(c echo.Context) error {
	ctx := c.Request().Context()

	teamIDStr := c.Param("id")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: "Invalid team ID format",
		})
	}


		teampgUUID := pgtype.UUID{
	Bytes: teamID,
	Valid: true,
}

	// Get all users in the team and filter for leader
	users, err := db.Queries.GetUsersByTeamId(ctx, teampgUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "Failed to fetch team members",
		})
	}

	// Get full user details for the leader
	var leaderUser sqlc.User
	leaderFound := false
	for _, member := range users {
		// Get the full user by email to check is_leader
		user, err := db.Queries.GetUserByEmail(ctx, member.Email)
		if err == nil && user.IsLeader {
			leaderUser = user
			leaderFound = true
			break
		}
	}

	if !leaderFound {
		return c.JSON(http.StatusNotFound, &models.Response{
			Status:  "fail",
			Message: "Team leader not found",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Team leader fetched successfully",
		Data: map[string]interface{}{
			"user": leaderUser,
		},
	})
}
func GetTeamsByTrack(c echo.Context)error{
   trackParam:=c.Param("track")

	track := strings.ToLower(trackParam)

	teams,err := db.Queries.GetTeamByTrack(c.Request().Context(),track)

	if err!=nil{
		return c.JSON(http.StatusInternalServerError,&models.Response {
			Status : "fail",
			Message: err.Error(),

		})

	}

	return c.JSON(http.StatusOK,&models.Response{
		Status:"success",
		Message : "Teams fetched successfully by track",
		Data: map[string]interface {}{
			"teams": teams,

		},

	})

	 
}

// BanTeam bans a team by setting is_banned to true
func BanTeam(c echo.Context) error {
	var payload dto.BanTeamRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status: "fail",
			Data:   utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	teamID := pgtype.UUID{Bytes: payload.TeamId, Valid: true}
	team, err := db.Queries.GetTeamById(ctx, teamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: "Team does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	// Update team to set is_banned to true
	err = db.Queries.UpdateTeam(ctx, sqlc.UpdateTeamParams{
		ID:             teamID,
		Name:           team.Name,
		TeamSize:       team.TeamSize,
		RoundQualified: team.RoundQualified,
		IsBanned:       true,
		TotalScore:     team.TotalScore,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Team banned successfully",
		Data:    map[string]interface{}{},
	})
}

// UnBanTeam unbans a team by setting is_banned to false
func UnBanTeam(c echo.Context) error {
	var payload dto.UnBanTeamRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status: "fail",
			Data:   utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	teamID := pgtype.UUID{Bytes: payload.TeamId, Valid: true}
	team, err := db.Queries.GetTeamById(ctx, teamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: "Team does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	// Update team to set is_banned to false
	err = db.Queries.UpdateTeam(ctx, sqlc.UpdateTeamParams{
		ID:             teamID,
		Name:           team.Name,
		TeamSize:       team.TeamSize,
		RoundQualified: team.RoundQualified,
		IsBanned:       false,
		TotalScore:     team.TotalScore,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Team unbanned successfully",
		Data:    map[string]interface{}{},
	})
}

// BanUser bans a user by setting is_banned to true
func BanUser(c echo.Context) error {
	var payload dto.BanUserRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status: "fail",
			Data:   utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	// Check if user exists
	_, err := db.Queries.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: "User does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	// Ban the user
	err = db.Queries.BanUser(ctx, payload.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "User banned successfully",
		Data:    map[string]interface{}{},
	})
}

// UnbanUser unbans a user by setting is_banned to false
func UnbanUser(c echo.Context) error {
	var payload dto.UnbanUserRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status: "fail",
			Data:   utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	// Check if user exists
	_, err := db.Queries.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Status:  "fail",
				Message: "User does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	// Unban the user
	err = db.Queries.UnbanUser(ctx, payload.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "User unbanned successfully",
		Data:    map[string]interface{}{},
	})
}






