package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"calendar/db"
)

type APIServer struct {
	db  *db.Database
	mux *http.ServeMux
}

func NewAPIServer(database *db.Database) *APIServer {
	s := &APIServer{
		db:  database,
		mux: http.NewServeMux(),
	}

	// ===== ROUTES =====
	s.mux.HandleFunc("/ping", s.withCORS(s.ping))

	s.mux.HandleFunc("/api/login", s.withCORS(s.handleLogin))
	s.mux.HandleFunc("/api/register", s.withCORS(s.handleRegister))
	s.mux.HandleFunc("/api/events", s.withCORS(s.handleEvents))
	s.mux.HandleFunc("/api/events/", s.withCORS(s.handleEventByID))

	return s
}

func (s *APIServer) Start(port int) error {
	addr := fmt.Sprintf(":%d", port)

	log.Println("HTTP SERVER STARTING ON", addr)

	server := &http.Server{
		Addr:    addr,
		Handler: s.mux, // 👈 ВАЖНО: только этот mux
	}

	return server.ListenAndServe()
}

//
// ================= DEBUG =================
//

func (s *APIServer) ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong"))
}

//
// ================= MIDDLEWARE =================
//

func (s *APIServer) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		log.Println("REQ:", r.Method, r.URL.Path)

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// защита от падений
		defer func() {
			if err := recover(); err != nil {
				log.Println("PANIC RECOVERED:", err)
				http.Error(w, "internal server error", 500)
			}
		}()

		next(w, r)
	}
}

//
// ================= HELPERS =================
//

func sendJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, msg string, status int) {
	sendJSON(w, map[string]string{"error": msg}, status)
}

//
// ================= HANDLERS =================
//

func (s *APIServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid body", http.StatusBadRequest)
		return
	}

	userID, err := s.db.Login(req.Login, req.Password)
	if err != nil {
		sendError(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	sendJSON(w, map[string]any{
		"user_id": userID,
		"token":   fmt.Sprintf("token-%d", userID),
	}, http.StatusOK)
}

func (s *APIServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := s.db.Register(req.Login, req.Password); err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	sendJSON(w, map[string]string{"message": "registered"}, http.StatusCreated)
}

func (s *APIServer) handleEvents(w http.ResponseWriter, r *http.Request) {

	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil {
		sendError(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	switch r.Method {

	case http.MethodGet:
		startStr := r.URL.Query().Get("start")
		if startStr == "" {
			sendError(w, "start required", http.StatusBadRequest)
			return
		}

		start, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			sendError(w, "invalid date", http.StatusBadRequest)
			return
		}

		year, month, _ := start.Date()

		events, err := s.db.GetEventsByMonth(userID, year, int(month))
		if err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		sendJSON(w, events, http.StatusOK)

	case http.MethodPost:
		var req struct {
			Title       string  `json:"title"`
			Description string  `json:"description"`
			EventDate   string  `json:"event_date"`
			EventTime   *string `json:"event_time"`
			Color       string  `json:"color"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, "invalid body", http.StatusBadRequest)
			return
		}

		eventDate, err := time.Parse("2006-01-02", req.EventDate)
		if err != nil {
			sendError(w, "invalid date", http.StatusBadRequest)
			return
		}

		var eventTime *time.Time
		if req.EventTime != nil && *req.EventTime != "" {
			t, err := time.Parse("15:04:05", *req.EventTime)
			if err != nil {
				sendError(w, "invalid time", http.StatusBadRequest)
				return
			}
			eventTime = &t
		}

		if req.Color == "" {
			req.Color = "#34C759"
		}

		if err := s.db.AddEvent(userID, req.Title, req.Description, eventDate, eventTime, req.Color); err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		sendJSON(w, map[string]string{"message": "created"}, http.StatusCreated)

	default:
		sendError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleEventByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		sendError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		sendError(w, "missing id", http.StatusBadRequest)
		return
	}

	eventID, err := strconv.Atoi(parts[3])
	if err != nil {
		sendError(w, "invalid id", http.StatusBadRequest)
		return
	}

	userID, _ := strconv.Atoi(r.URL.Query().Get("user_id"))

	if err := s.db.DeleteEvent(eventID, userID); err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, map[string]string{"message": "deleted"}, http.StatusOK)
}
