// FarazSMS · IranPayamak (فراز اس ام اس · ایران پیامک) — https://farazsms.com · https://iranpayamak.com
package farazsms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DefaultBaseURL is the IranPayamak / FarazSMS web service base URL.
const DefaultBaseURL = "https://api.iranpayamak.com"

// DefaultLine is the default sender line used when none is provided.
const DefaultLine = "90008361"

// Client is a FarazSMS / IranPayamak API client.
type Client struct {
	Key     string
	BaseURL string
	HTTP    *http.Client
}

// New returns a Client configured with the given API key and sensible defaults.
func New(apiKey string) *Client {
	return &Client{
		Key:     apiKey,
		BaseURL: DefaultBaseURL,
		HTTP:    http.DefaultClient,
	}
}

// Request performs a low-level call against any endpoint. It sets the Api-Key
// and Accept headers (and Content-Type when a body is supplied), decodes the
// {status, data, message} envelope, and returns an error wrapping the HTTP
// status and message when the envelope status is "error".
func (c *Client) Request(method, path string, body any) (map[string]any, error) {
	var reader io.Reader
	hasBody := body != nil
	if hasBody {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("farazsms: marshal body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("farazsms: new request: %w", err)
	}
	req.Header.Set("Api-Key", c.Key)
	req.Header.Set("Accept", "application/json")
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("farazsms: do request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("farazsms: read body: %w", err)
	}

	var env map[string]any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &env); err != nil {
			return nil, fmt.Errorf("farazsms: decode envelope (HTTP %d): %w", resp.StatusCode, err)
		}
	}

	if status, _ := env["status"].(string); status == "error" {
		msg, _ := env["message"].(string)
		return env, fmt.Errorf("farazsms: API error (HTTP %d): %s", resp.StatusCode, msg)
	}

	return env, nil
}

// line returns the supplied line or the package default when empty.
func line(l string) string {
	if l == "" {
		return DefaultLine
	}
	return l
}

// Balance returns the account credit balance.
func (c *Client) Balance() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/balance", nil)
}

// Profile returns the account profile information.
func (c *Client) Profile() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/profile", nil)
}

// Lines returns the sender lines available on the account.
func (c *Client) Lines() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/lines", nil)
}

// SendPattern sends a pattern (template) message to a single recipient.
func (c *Client) SendPattern(code, recipient string, attributes map[string]string, line_ string) (map[string]any, error) {
	body := map[string]any{
		"code":          code,
		"recipient":     recipient,
		"variable":      attributes,
		"sender":        line(line_),
		"number_format": "english",
	}
	return c.Request(http.MethodPost, "/ws/v1/sms/pattern", body)
}

// SendSimple sends the same plain text to one or more recipients.
func (c *Client) SendSimple(text string, recipients []string, line_ string) (map[string]any, error) {
	body := map[string]any{
		"text":          text,
		"recipients":    recipients,
		"sender":        line(line_),
		"number_format": "english",
	}
	return c.Request(http.MethodPost, "/ws/v1/sms/simple", body)
}

// SendVariable sends per-recipient variable messages. Each recipient map
// carries its own destination and substitution values.
func (c *Client) SendVariable(text string, recipients []map[string]string, line_ string) (map[string]any, error) {
	body := map[string]any{
		"text":          text,
		"recipients":    recipients,
		"sender":        line(line_),
		"number_format": "english",
	}
	return c.Request(http.MethodPost, "/ws/v1/sms/variable", body)
}

// CreatePattern registers a new message pattern (template).
func (c *Client) CreatePattern(payload map[string]any) (map[string]any, error) {
	return c.Request(http.MethodPost, "/ws/v1/pattern", payload)
}

// Patterns lists the account's message patterns.
func (c *Client) Patterns() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/pattern", nil)
}

// Inbox returns received messages for the given page and limit.
func (c *Client) Inbox(page, limit int) (map[string]any, error) {
	return c.Request(http.MethodGet, fmt.Sprintf("/ws/v1/inbox?page=%d&limit=%d", page, limit), nil)
}

// SendRequests lists prior send requests.
func (c *Client) SendRequests() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/send-requests", nil)
}

// Phonebooks lists the account's phonebooks.
func (c *Client) Phonebooks() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/phonebooks", nil)
}

// Provinces lists available provinces.
func (c *Client) Provinces() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/provinces", nil)
}

// NumberBanks lists available number banks.
func (c *Client) NumberBanks() (map[string]any, error) {
	return c.Request(http.MethodGet, "/ws/v1/number-banks", nil)
}
