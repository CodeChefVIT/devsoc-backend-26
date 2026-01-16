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
				"type": map[string]string{
					"type": "keyword",
				},
				"method": map[string]string{
					"type": "keyword",
				},
				"url": map[string]string{
					"type": "keyword",
				},
				"ip_address": map[string]string{
					"type": "ip",
				},
				"user_agent": map[string]string{
					"type": "text",
				},
				"created_by": map[string]string{
					"type": "keyword",
				},
				"created_at": map[string]string{
					"type": "date",
				},
				"body": map[string]string{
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

func IndexLogs(ctx context.Context, log dto.Log) error {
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
