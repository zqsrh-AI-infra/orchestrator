package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Client struct {
	client     *http.Client
	logger     *zap.Logger
	maxRetries int
}

type InferenceRequest struct {
	ModelID  string                 `json:"model_id"`
	Input    map[string]interface{} `json:"input"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type InferenceResponse struct {
	Output    map[string]interface{} `json:"output"`
	ModelID   string                 `json:"model_id"`
	LatencyMs int64                  `json:"latency_ms"`
}

func NewClient(logger *zap.Logger) *Client {
	return &Client{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConnsPerHost: 100,
			},
			Timeout: 30 * time.Second,
		},
		logger:     logger,
		maxRetries: 3,
	}
}

func (c *Client) Infer(ctx context.Context, addr string, req *InferenceRequest) (*InferenceResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			c.logger.Info("Retrying inference request",
				zap.String("addr", addr),
				zap.Int("attempt", attempt),
				zap.Error(lastErr))

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * 200 * time.Millisecond):
			}
		}

		resp, err := c.doRequest(ctx, addr, body)
		if err == nil {
			return resp, nil
		}
		lastErr = err

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	c.logger.Error("Inference failed after retries",
		zap.String("addr", addr),
		zap.Int("max_retries", c.maxRetries),
		zap.Error(lastErr))

	return nil, fmt.Errorf("inference failed after %d retries: %w", c.maxRetries, lastErr)
}

func (c *Client) doRequest(ctx context.Context, addr string, body []byte) (*InferenceResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, addr+"/infer", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("inference returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var inferenceResp InferenceResponse
	if err := json.Unmarshal(respBody, &inferenceResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &inferenceResp, nil
}

func (c *Client) Close() error {
	c.client.CloseIdleConnections()
	return nil
}