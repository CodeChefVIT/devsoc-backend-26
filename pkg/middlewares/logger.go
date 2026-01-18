package middlewares

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func RequestLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		req := c.Request()

		var bodyBytes []byte
		if req.Body != nil {
			bodyBytes, _ = io.ReadAll(req.Body)
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		var createdBy pgtype.Text
		if uid, ok := c.Get("user_id").(string); ok && uid != "" {
			createdBy = pgtype.Text{String: uid, Valid: true}
		} else {
			createdBy = pgtype.Text{Valid: false}
		}

		log := sqlc.CreateLogParams{
			Type:   "request",
			Method: req.Method,
			Url:    req.URL.Path,
			IpAddress: pgtype.Text{
				String: c.RealIP(),
				Valid:  true,
			},
			UserAgent: pgtype.Text{
				String: req.UserAgent(),
				Valid:  true,
			},
			Body:      sanitizeBody(bodyBytes),
			CreatedBy: createdBy,
		}

		go func(ctx context.Context, log sqlc.CreateLogParams) {
			_ = db.Queries.CreateLog(ctx, log)

			esLog := dto.Log{
				Type:      log.Type,
				Method:    log.Method,
				URL:       log.Url,
				IPAddress: log.IpAddress.String,
				UserAgent: log.UserAgent.String,
				CreatedAt: time.Now(),
			}

			if log.CreatedBy.Valid {
				idstr := log.CreatedBy.String()
				esLog.CreatedBy = &idstr
			}

			if len(log.Body) > 0 {
				var body interface{}
				_ = json.Unmarshal(log.Body, &body)
				esLog.Body = body
			}

			_ = elastic.IndexLog(ctx, esLog)

		}(context.Background(), log)

		return next(c)
	}
}

func sanitizeBody(body []byte) []byte {
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil
	}

	for _, k := range []string{"password", "otp", "token"} {
		if _, ok := m[k]; ok {
			m[k] = "***"
		}
	}

	b, _ := json.Marshal(m)
	return b
}
