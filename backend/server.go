package backend

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

const (
	DefaultPort = 8765
	Version     = "1.0.0"
)

// Session represents a game session
type Session struct {
	ID        string
	Engine    *Engine
	CreatedAt time.Time
	LastActive time.Time
}

// Server is the HTTP API server
type Server struct {
	mu        sync.RWMutex
	sessions  map[string]*Session
	router    *mux.Router
	server    *http.Server
	startTime time.Time
	port      int
}

// NewServer creates a new API server
func NewServer(port int) *Server {
	s := &Server{
		sessions:  make(map[string]*Session),
		startTime: time.Now(),
		port:      port,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	r := mux.NewRouter()

	// API v1 routes
	api := r.PathPrefix("/api/v1").Subrouter()

	// Health check
	api.HandleFunc("/health", s.handleHealth).Methods("GET")

	// Session management
	api.HandleFunc("/sessions", s.handleCreateSession).Methods("POST")
	api.HandleFunc("/sessions", s.handleListSessions).Methods("GET")
	api.HandleFunc("/sessions/{id}", s.handleDeleteSession).Methods("DELETE")

	// Game lifecycle
	api.HandleFunc("/sessions/{id}/start", s.handleStartGame).Methods("POST")
	api.HandleFunc("/sessions/{id}/round", s.handleStartRound).Methods("POST")
	api.HandleFunc("/sessions/{id}/reset", s.handleResetGame).Methods("POST")

	// Player actions
	api.HandleFunc("/sessions/{id}/move", s.handleMovePlayer).Methods("POST")
	api.HandleFunc("/sessions/{id}/position", s.handleSetPosition).Methods("POST")

	// Game state
	api.HandleFunc("/sessions/{id}/state", s.handleGetState).Methods("GET")
	api.HandleFunc("/sessions/{id}/config", s.handleGetConfig).Methods("GET")
	api.HandleFunc("/sessions/{id}/stats", s.handleGetStats).Methods("GET")
	api.HandleFunc("/sessions/{id}/stats/save", s.handleSaveStats).Methods("POST")

	// Update endpoint (for clients that need to trigger updates)
	api.HandleFunc("/sessions/{id}/update", s.handleUpdate).Methods("POST")

	s.router = r
}

// Start starts the HTTP server
func (s *Server) Start() error {
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(s.router)

	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting server on port %d", s.port)
	return s.server.ListenAndServe()
}

// StartAsync starts the server in a goroutine
func (s *Server) StartAsync() {
	go func() {
		if err := s.Start(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}()
}

// Stop gracefully stops the server
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.server.Shutdown(ctx)
}

// generateSessionID creates a unique session ID
func generateSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Helper functions for responses

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{
		Error:   http.StatusText(status),
		Code:    status,
		Message: message,
	})
}

// getSession retrieves a session or returns an error
func (s *Server) getSession(id string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[id]
	if !ok {
		return nil, fmt.Errorf("session not found: %s", id)
	}

	session.LastActive = time.Now()
	return session, nil
}

// Handler implementations

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	sessionCount := len(s.sessions)
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, HealthResponse{
		Status:   "ok",
		Version:  Version,
		Uptime:   int64(time.Since(s.startTime).Seconds()),
		Sessions: sessionCount,
	})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Use default config if no body provided
		req.Config = DefaultConfig()
	}

	// Validate config
	if req.Config.ViewportWidth == 0 {
		req.Config = DefaultConfig()
	}

	sessionID := generateSessionID()
	engine := NewEngine(req.Config)
	engine.LoadStats() // Load any existing stats

	session := &Session{
		ID:         sessionID,
		Engine:     engine,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}

	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()

	log.Printf("Created session: %s", sessionID)
	writeJSON(w, http.StatusCreated, CreateSessionResponse{SessionID: sessionID})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type sessionInfo struct {
		ID         string    `json:"id"`
		CreatedAt  time.Time `json:"created_at"`
		LastActive time.Time `json:"last_active"`
		State      string    `json:"state"`
	}

	sessions := make([]sessionInfo, 0, len(s.sessions))
	for _, session := range s.sessions {
		state := session.Engine.GetGameState()
		sessions = append(sessions, sessionInfo{
			ID:         session.ID,
			CreatedAt:  session.CreatedAt,
			LastActive: session.LastActive,
			State:      state.State.String(),
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": sessions,
	})
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if ok {
		session.Engine.SaveStats() // Save stats before deleting
		delete(s.sessions, sessionID)
	}
	s.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}

	log.Printf("Deleted session: %s", sessionID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleStartGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	var req struct {
		Config GameConfig `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Config = DefaultConfig()
	}

	if req.Config.ViewportWidth == 0 {
		req.Config = session.Engine.GetConfig()
	}

	if err := session.Engine.StartGame(req.Config); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleStartRound(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if err := session.Engine.StartRound(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleResetGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if err := session.Engine.ResetGame(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleMovePlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	var req MovePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := session.Engine.MovePlayer(req.PlayerID, req.Direction); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleSetPosition(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	var req SetPositionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := session.Engine.SetPlayerPosition(req.PlayerID, req.Position); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleGetState(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ConfigResponse{Config: session.Engine.GetConfig()})
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, StatsResponse{Stats: session.Engine.GetStats()})
}

func (s *Server) handleSaveStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if err := session.Engine.SaveStats(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	session, err := s.getSession(vars["id"])
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	var req struct {
		DeltaTime float64 `json:"dt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.DeltaTime = 1.0 / 60.0 // Default to ~60fps
	}

	if err := session.Engine.Update(req.DeltaTime); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, GameStateResponse{State: session.Engine.GetGameState()})
}

// WaitForReady blocks until the server is ready or timeout
func (s *Server) WaitForReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("http://localhost:%d/api/v1/health", s.port)

	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("server not ready after %v", timeout)
}
