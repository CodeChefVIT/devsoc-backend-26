package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
)

const logsIndex = "logs"

func CheckLogsIndex(ctx context.Context) error {
	res, err := Client.Indices.Exists([]string{logsIndex})
	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.StatusCode == 200 {
		return nil
	}

	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"type": map[string]interface{}{
					"type": "keyword",
				},
				"method": map[string]interface{}{
					"type": "keyword",
				},
				"url": map[string]interface{}{
					"type": "text",
				},
				"ip_address": map[string]interface{}{
					"type": "ip",
				},
				"user_agent": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"created_by": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"body": map[string]interface{}{
					"type": "object",
				},
			},
		},
	}

	body, _ := json.Marshal(mapping)

	createRes, err := Client.Indices.Create(
		logsIndex,
		Client.Indices.Create.WithContext(ctx),
		Client.Indices.Create.WithBody(bytes.NewReader((body))),
	)

	if err != nil {
		return err
	}

	defer createRes.Body.Close()

	if createRes.IsError() {
		return fmt.Errorf("Failed to create logs indexing for elastic client")
	}

	return nil
}

func IndexLog(ctx context.Context, log dto.Log) error {
	if Client == nil {
		return nil
	}
	body, err := json.Marshal(log)
	if err != nil {
		return err
	}

	res, err := Client.Index(
		logsIndex,
		bytes.NewReader(body),
		Client.Index.WithContext(ctx),
	)

	if err != nil {
		return err
	}

	defer res.Body.Close()

	return nil
}
