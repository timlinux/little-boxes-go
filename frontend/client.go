package frontend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/timlinux/little-boxes/backend"
)

// Client implements backend.GameAPI via HTTP calls
type Client struct {
	baseURL   string
	sessionID string
	client    *http.Client
}

// NewClient creates a new HTTP client for the game API
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreateSession creates a new game session
func (c *Client) CreateSession(config backend.GameConfig) error {
	req := backend.CreateSessionRequest{Config: config}
	body, _ := json.Marshal(req)

	resp, err := c.client.Post(c.baseURL+"/api/v1/sessions", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return c.parseError(resp)
	}

	var result backend.CreateSessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	c.sessionID = result.SessionID
	return nil
}

// DeleteSession deletes the current session
func (c *Client) DeleteSession() error {
	if c.sessionID == "" {
		return nil
	}

	req, _ := http.NewRequest("DELETE", c.endpoint("/sessions/"+c.sessionID), nil)
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	defer resp.Body.Close()

	c.sessionID = ""
	return nil
}

// GetSessionID returns the current session ID
func (c *Client) GetSessionID() string {
	return c.sessionID
}

func (c *Client) endpoint(path string) string {
	return c.baseURL + "/api/v1" + path
}

func (c *Client) sessionEndpoint(path string) string {
	return c.endpoint("/sessions/" + c.sessionID + path)
}

func (c *Client) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var errResp backend.ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return fmt.Errorf("%s: %s", errResp.Error, errResp.Message)
}

func (c *Client) postJSON(path string, data interface{}) (*http.Response, error) {
	body, _ := json.Marshal(data)
	return c.client.Post(c.sessionEndpoint(path), "application/json", bytes.NewReader(body))
}

// StartGame starts a new game with the given configuration
func (c *Client) StartGame(config backend.GameConfig) error {
	resp, err := c.postJSON("/start", map[string]interface{}{"config": config})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// StartRound starts a new round
func (c *Client) StartRound() error {
	resp, err := c.client.Post(c.sessionEndpoint("/round"), "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// EndRound ends the current round
func (c *Client) EndRound() error {
	// The server handles round endings automatically
	return nil
}

// ResetGame resets the game to initial state
func (c *Client) ResetGame() error {
	resp, err := c.client.Post(c.sessionEndpoint("/reset"), "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// MovePlayer moves a player in a direction
func (c *Client) MovePlayer(playerID int, direction backend.MoveDirection) error {
	req := backend.MovePlayerRequest{
		PlayerID:  playerID,
		Direction: direction,
	}
	resp, err := c.postJSON("/move", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// SetPlayerPosition sets a player's position directly
func (c *Client) SetPlayerPosition(playerID int, pos backend.Position) error {
	req := backend.SetPositionRequest{
		PlayerID: playerID,
		Position: pos,
	}
	resp, err := c.postJSON("/position", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// GetGameState returns a snapshot of the current game state
func (c *Client) GetGameState() *backend.GameState {
	resp, err := c.client.Get(c.sessionEndpoint("/state"))
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var result backend.GameStateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil
	}
	return result.State
}

// GetConfig returns the current game configuration
func (c *Client) GetConfig() backend.GameConfig {
	resp, err := c.client.Get(c.sessionEndpoint("/config"))
	if err != nil {
		return backend.DefaultConfig()
	}
	defer resp.Body.Close()

	var result backend.ConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return backend.DefaultConfig()
	}
	return result.Config
}

// GetStats returns the current game statistics
func (c *Client) GetStats() *backend.GameStats {
	resp, err := c.client.Get(c.sessionEndpoint("/stats"))
	if err != nil {
		return backend.NewGameStats()
	}
	defer resp.Body.Close()

	var result backend.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return backend.NewGameStats()
	}
	return result.Stats
}

// Update triggers a game state update
func (c *Client) Update(dt float64) error {
	resp, err := c.postJSON("/update", map[string]float64{"dt": dt})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// SaveStats saves the game statistics to disk
func (c *Client) SaveStats() error {
	resp, err := c.client.Post(c.sessionEndpoint("/stats/save"), "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseError(resp)
	}
	return nil
}

// LoadStats loads the game statistics from disk
func (c *Client) LoadStats() error {
	// Stats are loaded when session is created
	return nil
}

// WaitForServer waits for the server to become available
func (c *Client) WaitForServer(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	healthURL := c.baseURL + "/api/v1/health"

	for time.Now().Before(deadline) {
		resp, err := c.client.Get(healthURL)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("server not available after %v", timeout)
}
