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
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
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

		var createdBy *string
		if uid, ok := c.Get("user_id").(string); ok && uid != "" {
			createdBy = &uid
		}

		ip := c.RealIP()
		ua := req.UserAgent()

		log := sqlc.CreateLogParams{
			Type:      "request",
			Method:    req.Method,
			Url:       req.URL.Path,
			IpAddress: &ip,
			UserAgent: &ua,
			Body:      sanitizeBody(bodyBytes),
			CreatedBy: createdBy,
		}

		go func(ctx context.Context, log sqlc.CreateLogParams) {
			_ = db.Queries.CreateLog(ctx, log)

			esLog := dto.Log{
				Type:      log.Type,
				Method:    log.Method,
				URL:       log.Url,
				IPAddress: *log.IpAddress,
				UserAgent: *log.UserAgent,
				CreatedAt: time.Now(),
			}

			if log.CreatedBy != nil {
				esLog.CreatedBy = log.CreatedBy
			}

			if len(log.Body) > 0 {
				var body interface{}
				_ = json.Unmarshal(log.Body, &body)
				esLog.Body = body
			}

			_ = elastic.IndexLog(ctx, esLog)

		}(utils.ServerContext(), log)

		return next(c)
	}
}

func sanitizeBody(body []byte) []byte {
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return nil
	}

	for _, k := range []string{"token"} {
		if _, ok := m[k]; ok {
			m[k] = "***"
		}
	}

	b, _ := json.Marshal(m)
	return b
}
