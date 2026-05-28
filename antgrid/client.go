package antgrid

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.antgrid.io/v1"

// AntgridError is returned when the API responds with an error.
type AntgridError struct {
	StatusCode int
	Message    string
}

func (e *AntgridError) Error() string {
	return fmt.Sprintf("antgrid: %s (status %d)", e.Message, e.StatusCode)
}

// Client is the Antgrid API client.
type Client struct {
	baseURL    string
	apiKey     string
	secret     string
	httpClient *http.Client
	Wallets    *WalletsService
}

// NewClient creates a new Antgrid client.
func NewClient(apiKey, secret string) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		apiKey:  apiKey,
		secret:  secret,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	c.Wallets = &WalletsService{client: c}
	return c
}

// WithBaseURL sets a custom base URL.
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = strings.TrimRight(u, "/")
	return c
}

// Usage returns the current billing usage.
func (c *Client) Usage() (*Usage, error) {
	var u Usage
	if err := c.get("/usage", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// Audit returns audit log entries.
func (c *Client) Audit(params *AuditParams) ([]AuditEntry, error) {
	q := make(url.Values)
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Offset > 0 {
			q.Set("offset", strconv.Itoa(params.Offset))
		}
		if params.Action != "" {
			q.Set("action", params.Action)
		}
		if params.WalletID != "" {
			q.Set("wallet_id", params.WalletID)
		}
	}
	var entries []AuditEntry
	path := "/audit"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	if err := c.get(path, nil, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// HTTP helpers

func (c *Client) get(path string, params url.Values, out interface{}) error {
	u := c.baseURL + path
	if params != nil && len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

func (c *Client) post(path string, body interface{}, out interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	return c.do(req, out)
}

func (c *Client) delete(path string, out interface{}) error {
	req, err := http.NewRequest("DELETE", c.baseURL+path, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out interface{}) error {
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("X-API-Secret", c.secret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "antgrid-go/0.1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var errResp struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		msg := string(body)
		if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
			msg = errResp.Error.Message
		}
		return &AntgridError{StatusCode: resp.StatusCode, Message: msg}
	}

	if out != nil {
		return json.Unmarshal(body, out)
	}
	return nil
}
