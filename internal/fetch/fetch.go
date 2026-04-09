// Package fetch retrieves passage HTML from BibleGateway.
package fetch

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const baseURL = "https://www.biblegateway.com/passage/"

// Client fetches passage HTML from BibleGateway.
type Client struct {
	HTTP *http.Client
}

// New returns a Client with sensible timeouts.
func New() *Client {
	return &Client{
		HTTP: &http.Client{Timeout: 30 * time.Second},
	}
}

// Fetch returns the raw HTML for the given reference and version.
func (c *Client) Fetch(reference, version string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("interface", "print")
	q.Set("version", version)
	q.Set("search", reference)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "bg2md-go/0.1 (+https://github.com/jgclark/BibleGateway-to-Markdown)")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("biblegateway returned %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// URLFor returns the URL that would be fetched, useful for --verbose.
func URLFor(reference, version string) string {
	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("interface", "print")
	q.Set("version", version)
	q.Set("search", reference)
	u.RawQuery = q.Encode()
	return u.String()
}
