package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	token string
	http  *http.Client
}

func NewClient(
	token string,
) *Client {
	return &Client{
		token: token,
		http: &http.Client{
			Timeout: 40 * time.Second,
		},
	}
}

func (c *Client) url(
	method string,
) string {
	return fmt.Sprintf(
		"https://api.telegram.org/bot%s/%s",
		c.token,
		method,
	)
}

func (c *Client) call(
	ctx context.Context,
	method string,
	input any,
	output any,
) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf(
			"marshal telegram request: %w",
			err,
		)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.url(method),
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf(
			"create telegram request: %w",
			err,
		)
	}

	request.Header.Set(
		"Content-Type",
		"application/json",
	)

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf(
			"telegram request: %w",
			err,
		)
	}
	defer response.Body.Close()

	var result struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}

	if err := json.NewDecoder(
		response.Body,
	).Decode(&result); err != nil {
		return fmt.Errorf(
			"decode telegram response: %w",
			err,
		)
	}

	if !result.OK {
		return fmt.Errorf(
			"telegram api: %s",
			result.Description,
		)
	}

	if output != nil {
		if err := json.Unmarshal(
			result.Result,
			output,
		); err != nil {
			return fmt.Errorf(
				"decode telegram result: %w",
				err,
			)
		}
	}

	return nil
}
