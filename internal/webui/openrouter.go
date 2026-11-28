package webui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"compass/internal/openrouter"
	"compass/internal/settings"
)

// openRouterChat envia un prompt a OpenRouter y devuelve el texto de la
// respuesta. ctx permite abortar la peticion (boton Cancelar del commit).
func openRouterChat(ctx context.Context, endpoint, apiKey, model, prompt string) (string, error) {
	return openrouter.Chat(ctx, endpoint, apiKey, model, prompt)
}

// ModelOption es un modelo gratuito de OpenRouter listo para el selector.
type ModelOption struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Context int    `json:"context"`
}

type orModelsResponse struct {
	Data []struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		ContextLength int    `json:"context_length"`
		Pricing       struct {
			Prompt     string `json:"prompt"`
			Completion string `json:"completion"`
		} `json:"pricing"`
	} `json:"data"`
}

// modelSpeedRank ordena por familias que suelen ser rapidas. La API de
// OpenRouter no expone throughput, asi que usamos este heuristico.
func modelSpeedRank(id, name string) int {
	s := strings.ToLower(id + " " + name)
	switch {
	case strings.Contains(s, "flash"):
		return 0
	case strings.Contains(s, "mini"):
		return 1
	case strings.Contains(s, "small"):
		return 2
	case strings.Contains(s, "nano"):
		return 3
	case strings.Contains(s, "lite"):
		return 4
	case strings.Contains(s, "turbo"):
		return 5
	case strings.Contains(s, "instant"):
		return 6
	case strings.Contains(s, "haiku"):
		return 7
	}
	return 20
}

// ListModels devuelve los modelos GRATUITOS de OpenRouter ordenados por un
// heuristico de velocidad (familias flash/mini/small/lite/turbo primero) y,
// a igualdad, por contexto mas pequeno. No requiere API key.
func (b *Bridge) ListModels() []ModelOption {
	endpoint := strings.TrimRight(strings.TrimSpace(settings.Load().OpenRouterEndpoint), "/")
	if endpoint == "" {
		endpoint = "https://openrouter.ai/api/v1"
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(endpoint + "/models")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	var parsed orModelsResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil
	}

	out := make([]ModelOption, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		if strings.HasPrefix(m.ID, "~") { // alias internos de OpenRouter
			continue
		}
		free := strings.HasSuffix(m.ID, ":free") ||
			(strings.TrimSpace(m.Pricing.Prompt) == "0" && strings.TrimSpace(m.Pricing.Completion) == "0")
		if !free {
			continue
		}
		out = append(out, ModelOption{ID: m.ID, Name: m.Name, Context: m.ContextLength})
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := modelSpeedRank(out[i].ID, out[i].Name), modelSpeedRank(out[j].ID, out[j].Name)
		if ri != rj {
			return ri < rj
		}
		if out[i].Context != out[j].Context {
			return out[i].Context < out[j].Context
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ModelSpeedResult es el resultado de medir un modelo con una peticion real.
type ModelSpeedResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	MS    int64  `json:"ms"`
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// speedProbePrompt es corto a proposito: midelatencia de la API, no la
// redaccion. Los modelos de razonamiento pueden tardar mas, y eso tambien
// cuenta para elegir el mas rapido.
const speedProbePrompt = "Reply with exactly: OK"

// TestModelSpeeds mide cuanto tarda cada modelo en responder. endpoint y
// apiKey pueden venir del formulario (sin guardar); vacios usan los guardados.
// Se limita la concurrencia para no disparar el rate limit de los modelos
// gratuitos y se devuelve todo ordenado por tiempo, con los fallos al final.
func (b *Bridge) TestModelSpeeds(models []ModelOption, endpoint, apiKey string) []ModelSpeedResult {
	cfg := settings.Load()
	if v := strings.TrimSpace(endpoint); v != "" {
		cfg.OpenRouterEndpoint = v
	}
	if v := strings.TrimSpace(apiKey); v != "" {
		cfg.OpenRouterAPIKey = v
	}
	if strings.TrimSpace(cfg.OpenRouterEndpoint) == "" {
		cfg.OpenRouterEndpoint = "https://openrouter.ai/api/v1"
	}
	if strings.TrimSpace(cfg.OpenRouterAPIKey) == "" || len(models) == 0 {
		return []ModelSpeedResult{}
	}

	const workers = 3
	results := make([]ModelSpeedResult, len(models))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				m := models[i]
				start := time.Now()
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				_, err := openRouterChat(ctx, cfg.OpenRouterEndpoint, cfg.OpenRouterAPIKey, m.ID, speedProbePrompt)
				cancel()
				r := ModelSpeedResult{ID: m.ID, Name: m.Name, MS: time.Since(start).Milliseconds(), OK: err == nil}
				if err != nil {
					r.Error = err.Error()
				}
				results[i] = r
			}
		}()
	}
	for i := range models {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].OK != results[j].OK {
			return results[i].OK
		}
		return results[i].MS < results[j].MS
	})
	return results
}
