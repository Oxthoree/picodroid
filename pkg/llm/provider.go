package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"strconv"

	"picodroid/pkg/config"
)

type ActionDecision struct {
	Think        string   `json:"think,omitempty"`
	Plan         []string `json:"plan,omitempty"`
	PlanProgress string   `json:"planProgress,omitempty"`
	Action       string   `json:"action"`
	Reason       string   `json:"reason,omitempty"`
	
	Coordinates  []int             `json:"coordinates,omitempty"`
	Text         string            `json:"text,omitempty"`
	Direction    string            `json:"direction,omitempty"`
	Package      string            `json:"package,omitempty"`
	Activity     string            `json:"activity,omitempty"`
	URI          string            `json:"uri,omitempty"`
	Extras       map[string]string `json:"extras,omitempty"`
	Command      string            `json:"command,omitempty"`
	Filename     string            `json:"filename,omitempty"`
	Query        string            `json:"query,omitempty"`
	URL          string            `json:"url,omitempty"`
	Path         string            `json:"path,omitempty"`
	Source       string            `json:"source,omitempty"`
	Dest         string            `json:"dest,omitempty"`
	Code         int               `json:"code,omitempty"`
	Setting      string            `json:"setting,omitempty"`
}

type ChatMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type ContentPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL *struct {
		URL string `json:"url"`
	} `json:"image_url,omitempty"`
}

type Provider interface {
	GetDecision(ctx context.Context, messages []ChatMessage) (*ActionDecision, error)
}

type GenericOpenAIProvider struct {
	client  *http.Client
	apiKey  string
	model   string
	baseURL string
}

func NewGenericProvider() *GenericOpenAIProvider {
	return &GenericOpenAIProvider{
		client:  &http.Client{},
		apiKey:  config.AppConfig.LLMAPIKey,
		model:   config.AppConfig.GetModel(),
		baseURL: strings.TrimSuffix(config.AppConfig.LLMBaseURL, "/"),
	}
}

func (p *GenericOpenAIProvider) GetDecision(ctx context.Context, messages []ChatMessage) (*ActionDecision, error) {
	reqBody := map[string]interface{}{
		"model":           p.model,
		"messages":        p.transformMessages(messages),
		"response_format": map[string]string{"type": "json_object"},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("openai api error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	content := result.Choices[0].Message.Content
	return parseDecision(content)
}

func (p *GenericOpenAIProvider) transformMessages(msgs []ChatMessage) []interface{} {
	out := make([]interface{}, len(msgs))
	for i, m := range msgs {
		out[i] = m
	}
	return out
}

func parseDecision(content string) (*ActionDecision, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	
	var decision ActionDecision
	if strings.HasPrefix(content, "[") {
		var decisions []ActionDecision
		if err := json.Unmarshal([]byte(content), &decisions); err != nil {
			return nil, fmt.Errorf("failed to parse json array: %w\nContent: %s", err, content)
		}
		if len(decisions) > 0 {
			decision = decisions[0]
		} else {
			return nil, fmt.Errorf("empty action list received")
		}
	} else {
		if err := json.Unmarshal([]byte(content), &decision); err != nil {
			return nil, fmt.Errorf("failed to parse json response: %w\nContent: %s", err, content)
		}
	}
	
	if len(decision.Coordinates) == 1 {
		val := decision.Coordinates[0]
		s := fmt.Sprintf("%d", val)
		if len(s) == 6 {
		} else if len(s) == 7 {
			if x, err := strconv.Atoi(s[:3]); err == nil {
				if y, err := strconv.Atoi(s[3:]); err == nil {
					decision.Coordinates = []int{x, y}
				}
			}
		} else if len(s) == 8 {
            if x, err := strconv.Atoi(s[:4]); err == nil {
				if y, err := strconv.Atoi(s[4:]); err == nil {
					decision.Coordinates = []int{x, y}
				}
			}
        }
	}
	
	return &decision, nil
}

func GetProvider() Provider {
	if config.AppConfig.LLMProvider == "bedrock" {
		fmt.Println("Bedrock not yet implemented, falling back to generic")
	}
	return NewGenericProvider()
}
