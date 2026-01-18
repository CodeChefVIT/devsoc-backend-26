package elastic

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
)

func SearchLogs(ctx context.Context, query string) ([]dto.Log, error) {

	q := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{
						"wildcard": map[string]interface{}{
							"url": map[string]interface{}{
								"value":            "*" + query + "*",
								"case_insensitive": true,
							},
						},
					},
					{
						"match": map[string]interface{}{
							"user_agent": query,
						},
					},
					{
						"term": map[string]interface{}{
							"type": query,
						},
					},
				},
				"minimum_should_match": 1,
			},
		},
	}

	body, _ := json.Marshal(q)

	res, err := Client.Search(
		Client.Search.WithContext(ctx),
		Client.Search.WithIndex(logsIndex),
		Client.Search.WithBody(bytes.NewReader(body)),
	)

	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	var parsed struct {
		Hits struct {
			Hits []struct {
				Source dto.Log `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	_ = json.NewDecoder(res.Body).Decode(&parsed)

	logs := make([]dto.Log, 0)
	for _, hit := range parsed.Hits.Hits {
		logs = append(logs, hit.Source)
	}

	return logs, nil

}
