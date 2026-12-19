package judge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Möbel erkennen: a model outside the household is a named holder's lease (laib ADR 0011), which
// Homes may take for it and gives back (owner 2026-12-18: „In Homes, 500 Zeilen“).

// Leaser is the lease's holder for the probe.
const Leaser = "homes"

// Nimm asks the lease for model (ttl s); held by someone else is NotLoaded with the holder.
func (c *Client) Nimm(ctx context.Context, model string, ttl int) error {
	body, _ := json.Marshal(map[string]any{"model": model, "ttl_s": ttl, "holder": Leaser})
	_, err := c.do(ctx, http.MethodPost, c.lease(), c.Key, body)
	switch {
	case err != nil && strings.Contains(err.Error(), "HTTP 409"):
		if lerr := c.loadedAs(ctx, model); lerr != nil {
			return lerr // who holds it, as the lease says
		}
		return err
	case err != nil && strings.Contains(err.Error(), "HTTP 202"): // preparing: Bereit says when
		return nil
	}
	return err
}

// Gib gives the probe's lease back.
func (c *Client) Gib(ctx context.Context) error {
	body, _ := json.Marshal(map[string]string{"holder": Leaser})
	_, err := c.do(ctx, http.MethodDelete, c.lease(), c.Key, body)
	return err
}

// Bereit is nil once model is the one loaded and ready.
func (c *Client) Bereit(ctx context.Context, model string) error { return c.loadedAs(ctx, model) }

func (c *Client) lease() string { return strings.TrimSuffix(c.URL, "/v1") + "/api/model-lease" }

// Sehen asks model about the JPEGs bilder and returns its words, verbatim; abgeschnitten: it stopped at max_tokens.
func (c *Client) Sehen(ctx context.Context, model, frage string, bilder [][]byte) (text string, abgeschnitten bool, err error) {
	inhalt := []map[string]any{{"type": "text", "text": frage}}
	for _, b := range bilder {
		inhalt = append(inhalt, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)}})
	}
	body, err := json.Marshal(map[string]any{"model": model, "temperature": 0, "max_tokens": 2000, "messages": []map[string]any{{"role": "user", "content": inhalt}},
		"response_format": map[string]string{"type": "json_object"}, "chat_template_kwargs": map[string]any{"enable_thinking": false}})
	if err != nil {
		return "", false, err
	}
	raw, err := c.do(ctx, http.MethodPost, c.URL+"/chat/completions", c.Key, body)
	if err != nil {
		return "", false, err
	}
	var ans struct {
		Choices []struct {
			Message      struct{ Content string }
			FinishReason string `json:"finish_reason"`
		}
	}
	if json.Unmarshal(raw, &ans) != nil || len(ans.Choices) == 0 {
		return "", false, fmt.Errorf("judge: %s answered no chat completion", model)
	}
	return ans.Choices[0].Message.Content, ans.Choices[0].FinishReason == "length", nil
}
