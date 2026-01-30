package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"strings"

	"google.golang.org/adk/model"
	"google.golang.org/genai"
)

type openAIModel struct {
	baseURL   string
	modelName string
	client    *http.Client
}

// NewModel returns a model.LLM that communicates with an OpenAI-compatible API.
// baseURL should be the root URL (e.g., http://localhost:11434).
// The client will automatically append /v1/chat/completions or /api/chat.
func NewModel(baseURL, modelName string) model.LLM {
	return &openAIModel{
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		modelName: modelName,
		client:    &http.Client{},
	}
}

func (m *openAIModel) Name() string {
	return m.modelName
}

type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	// For Ollama native API compatibility if fallback is needed
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

func (m *openAIModel) GenerateContent(ctx context.Context, req *model.LLMRequest, stream bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		messages := []openAIMessage{}

		// Add system instruction if present
		if req.Config != nil && req.Config.SystemInstruction != nil {
			for _, part := range req.Config.SystemInstruction.Parts {
				if part.Text != "" {
					messages = append(messages, openAIMessage{
						Role:    "system",
						Content: part.Text,
					})
				}
			}
		}

		for _, content := range req.Contents {
			role := content.Role
			if role == "" || role == "user" {
				role = "user"
			} else if role == "model" {
				role = "assistant"
			}
			for _, part := range content.Parts {
				if part.Text != "" {
					messages = append(messages, openAIMessage{
						Role:    role,
						Content: part.Text,
					})
				}
			}
		}

		apiReq := openAIRequest{
			Model:    m.modelName,
			Messages: messages,
			Stream:   false,
		}

		body, err := json.Marshal(apiReq)
		if err != nil {
			yield(nil, err)
			return
		}

		// Try OpenAI standard endpoint first, then fallback to Ollama if it looks like an Ollama URL
		url := m.baseURL + "/v1/chat/completions"
		if strings.Contains(m.baseURL, "11434") && !strings.Contains(m.baseURL, "/v1") {
			// If it's the Ollama port and no /v1, we can try the native API if /v1 fails,
			// but most Ollama versions support /v1/chat/completions now.
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			yield(nil, err)
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := m.client.Do(httpReq)
		if err != nil {
			yield(nil, err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			// Fallback for older Ollama native API if /v1 failed and it's 404
			if resp.StatusCode == http.StatusNotFound && strings.Contains(m.baseURL, "11434") {
				fallbackURL := m.baseURL + "/api/chat"
				fallbackReq, _ := http.NewRequestWithContext(ctx, "POST", fallbackURL, bytes.NewReader(body))
				fallbackReq.Header.Set("Content-Type", "application/json")
				resp, err = m.client.Do(fallbackReq)
				if err != nil {
					yield(nil, err)
					return
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					fb, _ := io.ReadAll(resp.Body)
					yield(nil, fmt.Errorf("api error: %s", string(fb)))
					return
				}
			} else {
				yield(nil, fmt.Errorf("api error: %s", string(b)))
				return
			}
		}

		var apiResp openAIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			yield(nil, err)
			return
		}

		var content string
		if len(apiResp.Choices) > 0 {
			content = apiResp.Choices[0].Message.Content
		} else {
			content = apiResp.Message.Content // native Ollama fallback
		}

		yield(&model.LLMResponse{
			Content: &genai.Content{
				Parts: []*genai.Part{{Text: content}},
			},
		}, nil)
	}
}
