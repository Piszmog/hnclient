// Package hnclient provides a client for the Hacker News API.
package hnclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	// URLV0 is first version Hacker News's API.
	URLV0 = "https://hacker-news.firebaseio.com/v0"
)

// Client is the Hacker News API Client.
type Client struct {
	*http.Client

	baseURL string
}

// New creates a new Client.
func New(c *http.Client, baseURL string) *Client {
	return &Client{
		Client:  c,
		baseURL: baseURL,
	}
}

// GetItem retrieves an item.
//
// An item can be stories, comments, jobs, Ask HNs and even polls are just items. They're identified by their ids, which are unique integers.
func (c *Client) GetItem(ctx context.Context, id int64) (Item, error) {
	p, err := url.JoinPath(c.baseURL, "item", fmt.Sprintf("%d.json", id))
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	return UnmarshalItem(resp.Body)
}

// GetUser retrives user data.
//
// Users are identified by case-sensitive ids. Only users that have public activity (comments or story submissions)
// on the site are available through the API.
func (c *Client) GetUser(ctx context.Context, id string) (User, error) {
	p, err := url.JoinPath(c.baseURL, "user", id+".json")
	if err != nil {
		return User{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p, nil)
	if err != nil {
		return User{}, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return User{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	var user User
	err = json.NewDecoder(resp.Body).Decode(&user)
	return user, err
}

// GetMaxItem retrieves the largest item id.
func (c *Client) GetMaxItem(ctx context.Context) (int64, error) {
	p, err := url.JoinPath(c.baseURL, "maxitem.json")
	if err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	numberStr := strings.TrimSpace(string(body))
	return strconv.ParseInt(numberStr, 10, 64)
}

// GetTopStories retrieves up to the top and new 500 stories.
func (c *Client) GetTopStories(ctx context.Context) ([]int64, error) {
	return c.getStories(ctx, "topstories.json")
}

// GetAskStories retrieves up to the 200 latest ask stories.
func (c *Client) GetAskStories(ctx context.Context) ([]int64, error) {
	return c.getStories(ctx, "askstories.json")
}

// GetShowStories retrieves up to the 200 latest show stories.
func (c *Client) GetShowStories(ctx context.Context) ([]int64, error) {
	return c.getStories(ctx, "showstories.json")
}

// GetJobStories retrieves up to the 200 latest job stories.
func (c *Client) GetJobStories(ctx context.Context) ([]int64, error) {
	return c.getStories(ctx, "jobstories.json")
}

func (c *Client) getStories(ctx context.Context, path string) ([]int64, error) {
	p, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var data []int64
	err = json.NewDecoder(resp.Body).Decode(&data)
	return data, err
}

// GetUpdates retrieves item and profile changes.
func (c *Client) GetUpdates(ctx context.Context) (Updates, error) {
	p, err := url.JoinPath(c.baseURL, "updates.json")
	if err != nil {
		return Updates{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p, nil)
	if err != nil {
		return Updates{}, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return Updates{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	var updates Updates
	err = json.NewDecoder(resp.Body).Decode(&updates)
	return updates, err
}
