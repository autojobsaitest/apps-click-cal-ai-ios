package openai

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://api.openai.com/v1/chat/completions"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 25 * time.Second,
		},
	}
}

func (c *Client) AnalyzeFood(imageData []byte) (*FoodAnalysisResult, error) {
	b64Image := base64.StdEncoding.EncodeToString(imageData)
	dataURL := "data:image/jpeg;base64," + b64Image

	systemPrompt := `You are a food analysis expert. You MUST always respond with valid JSON only, no markdown, no explanation. If the image is not food, still respond with your best guess using the JSON format.`

	userPrompt := `Analyze this food image and respond with ONLY this JSON format:
{"dish_name":"food name","confidence":0.95,"calories":0,"protein_g":0,"carbs_g":0,"fat_g":0,"fiber_g":0,"ingredients":["ingredient1","ingredient2"],"portion_weight_g":0,"notes":"any relevant notes"}

Rules:
- Be specific with dish names
- Use accurate measurements in grams
- Confidence should be 0.0-1.0 based on how certain you are
- All numbers must be numbers, not strings
- Ingredients should be a list of ingredient name strings`

	reqBody := ChatCompletionRequest{
		Model:          "gpt-4o-mini",
		ResponseFormat: ResponseFormat{Type: "json_object"},
		Messages: []Message{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role: "user",
				Content: []ContentPart{
					{Type: "text", Text: userPrompt},
					{Type: "image_url", ImageURL: &ImageURL{
						URL:    dataURL,
						Detail: "high",
					}},
				},
			},
		},
		MaxTokens: 1000,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", baseURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp OpenAIErrorResponse
		if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("openai api error (%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("openai api error: HTTP %d", resp.StatusCode)
	}

	var completionResp ChatCompletionResponse
	if err := json.Unmarshal(body, &completionResp); err != nil {
		return nil, fmt.Errorf("decode openai response: %w", err)
	}

	if len(completionResp.Choices) == 0 {
		return nil, fmt.Errorf("openai returned no choices")
	}

	content := completionResp.Choices[0].Message.Content
	content = strings.TrimSpace(content)

	// Strip markdown code block wrappers if present
	if strings.HasPrefix(content, "```") {
		if idx := strings.Index(content, "\n"); idx != -1 {
			content = content[idx+1:]
		}
		if strings.HasSuffix(content, "```") {
			content = strings.TrimSuffix(content, "```")
			content = strings.TrimSpace(content)
		}
	}

	var result FoodAnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("decode food analysis (content: %s): %w", content[:min(len(content), 200)], err)
	}

	return &result, nil
}
