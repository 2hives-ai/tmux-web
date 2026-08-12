package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"tmux-web/internal/tmux"
	"tmux-web/internal/types"
)

type HTTPServer struct {
	tmux *tmux.Client
	hub  *Hub
}

func NewHTTPServer(tmuxClient *tmux.Client, hub *Hub) *HTTPServer {
	return &HTTPServer{tmux: tmuxClient, hub: hub}
}

func (s *HTTPServer) HandleSessions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		sessions, err := s.tmux.ListSessions()
		if err != nil {
			log.Printf("ListSessions error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(sessions)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		if err := s.tmux.NewSession(req.Name); err != nil {
			log.Printf("NewSession error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "created", Session: req.Name})
		w.WriteHeader(http.StatusCreated)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) HandleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	name = strings.Split(name, "/")[0]

	switch r.Method {
	case http.MethodDelete:
		if err := s.tmux.KillSession(name); err != nil {
			log.Printf("KillSession error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "killed", Session: name})
		w.WriteHeader(http.StatusOK)

	case http.MethodPatch:
		var req struct {
			NewName string `json:"new_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := s.tmux.RenameSession(name, req.NewName); err != nil {
			log.Printf("RenameSession error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "renamed", Session: req.NewName})
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/sessions", s.HandleSessions)
	mux.HandleFunc("/api/sessions/", s.HandleSession)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		HandleWebSocket(s.hub, w, r)
	})
}
