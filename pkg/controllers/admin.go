package controllers

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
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

func UpdatePanelMember(c echo.Context) error {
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

    found := false
    for i := range panel.Members {
        if panel.Members[i].Name == req.Name {
            panel.Members[i].Domains = req.Domains
            found = true
            break
        }
    }

    // if not found..add new member
    if !found {
        panel.Members = append(panel.Members, models.PanelMember{
            Name:    req.Name,
            Domains: req.Domains,
        })
    }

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
        Message: func() string {
            if found {
                return "Panel member updated"
            }
            return "Panel member added"
        }(),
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