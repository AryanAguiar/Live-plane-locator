package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type OpenSkyResponse struct {
	Time   int64           `json:"time"`
	States [][]interface{} `json:"states"`
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	username   string
	password   string
	lamin      string
	lamax      string
	lomin      string
	lomax      string
}

func NewClient(baseURL string, username string, password string, lamin string, lamax string, lomin string, lomax string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    baseURL,
		username:   username,
		password:   password,
		lamin:      lamin,
		lamax:      lamax,
		lomin:      lomin,
		lomax:      lomax,
	}
}

func (c *Client) FetchStates(ctx context.Context) (*OpenSkyResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/states/all", nil)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(c.username, c.password)

	q := req.URL.Query()
	q.Set("lamin", c.lamin)
	q.Set("lamax", c.lamax)
	q.Set("lomin", c.lomin)
	q.Set("lomax", c.lomax)
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := resp.Header.Get("Retry-After")
		return nil, fmt.Errorf("rate limited (429). You are sending requests too frequently. Retry-After: %s seconds", retryAfter)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var result OpenSkyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
