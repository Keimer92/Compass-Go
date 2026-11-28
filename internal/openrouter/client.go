// Package openrouter es el cliente minimo de la API de chat de OpenRouter
// (compatible con OpenAI). Solo usa la stdlib.
//
// POST <endpoint>/chat/completions
//
//	Authorization: Bearer <apiKey>
//	{ "model": "...", "messages": [...], "stream": false }
//
// Respuesta: { "choices": [ { "message": { "content": "..." } } ], "error"?: {...} }
//
// Lo comparten la generacion de mensajes de commit (internal/webui) y la de
// reglas de .gitignore (internal/aigitignore).
package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultEndpoint es la base de la API cuando el usuario no configura otra.
const DefaultEndpoint = "https://openrouter.ai/api/v1"

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// Chat envia un prompt a OpenRouter y devuelve el texto de la respuesta.
// ctx permite abortar la peticion desde la GUI.
func Chat(ctx context.Context, endpoint, apiKey, model, prompt string) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model:    model,
		Messages: []message{{Role: "user", Content: prompt}},
		Stream:   false,
	})
	if err != nil {
		return "", fmt.Errorf("no se pudo serializar la peticion: %w", err)
	}

	base := strings.TrimSpace(endpoint)
	if base == "" {
		base = DefaultEndpoint
	}
	url := strings.TrimRight(base, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("URL de OpenRouter invalida: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	// OpenRouter recomienda identificar la aplicacion que consume la API.
	req.Header.Set("HTTP-Referer", "https://github.com/compass-go")
	req.Header.Set("X-Title", "Compass Go")

	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("no se pudo contactar con OpenRouter: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("no se pudo leer la respuesta de OpenRouter: %w", err)
	}

	var parsed chatResponse
	_ = json.Unmarshal(raw, &parsed)

	if resp.StatusCode != http.StatusOK {
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			return "", fmt.Errorf("OpenRouter devolvio HTTP %d: %s", resp.StatusCode, strings.TrimSpace(parsed.Error.Message))
		}
		detail := strings.TrimSpace(string(raw))
		if len(detail) > 300 {
			detail = detail[:300]
		}
		return "", fmt.Errorf("OpenRouter devolvio HTTP %d: %s", resp.StatusCode, detail)
	}

	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", fmt.Errorf("OpenRouter: %s", strings.TrimSpace(parsed.Error.Message))
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("OpenRouter no devolvio contenido")
	}
	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("OpenRouter no devolvio contenido")
	}
	return content, nil
}
