package sdk

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Client struct {
	BaseURL string
}

type EvaluationRequest struct {
	UserID     string                 `json:"user_id"`
	Attributes map[string]interface{} `json:"attributes"`
}

type EvaluationResponse struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}

func NewClient(baseURL string) *Client {
	return &Client{BaseURL: baseURL}
}

func (c *Client) IsEnabled(key string, userID string, attributes map[string]interface{}) bool {
	reqBody, _ := json.Marshal(EvaluationRequest{
		UserID:     userID,
		Attributes: attributes,
	})

	resp, err := http.Post(c.BaseURL+"/evaluate/"+key, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return false // Default to false on error
	}
	defer resp.Body.Close()

	var res EvaluationResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return false
	}

	return res.Enabled
}
