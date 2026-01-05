package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"Assignment_2_YerkebulanAbdissattar/internal/model"
	"Assignment_2_YerkebulanAbdissattar/internal/store"
	"Assignment_2_YerkebulanAbdissattar/internal/worker"
)

type Server struct {
	store     *store.Store[string, string]
	worker    *worker.Worker
	requests  int64
	startTime time.Time
}

func NewServer(s *store.Store[string, string], w *worker.Worker) *Server {
	return &Server{
		store:     s,
		worker:    w,
		requests:  0,
		startTime: time.Now(),
	}
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/data", s.middleware(s.handleData))
	mux.HandleFunc("/data/", s.middleware(s.handleDataKey))
	mux.HandleFunc("/stats", s.middleware(s.handleStats))
	return mux
}

func (s *Server) middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&s.requests, 1)
		next(w, r)
	}
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.postData(w, r)
	case http.MethodGet:
		s.getAllData(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// POST /data
func (s *Server) postData(w http.ResponseWriter, r *http.Request) {
	var req model.DataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Key == "" || req.Value == "" {
		http.Error(w, "Key and value are required", http.StatusBadRequest)
		return
	}

	s.store.Set(req.Key, req.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(model.DataResponse{
		Key:   req.Key,
		Value: req.Value,
	})
}

// GET /data
func (s *Server) getAllData(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *Server) handleDataKey(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Path[len("/data/"):]
	if key == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.getData(w, r, key)
	case http.MethodDelete:
		s.deleteData(w, r, key)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /data/{key}
func (s *Server) getData(w http.ResponseWriter, r *http.Request, key string) {
	value, exists := s.store.Get(key)
	if !exists {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.DataResponse{
		Key:   key,
		Value: value,
	})
}

// DELETE /data/{key}
func (s *Server) deleteData(w http.ResponseWriter, r *http.Request, key string) {
	deleted := s.store.Delete(key)
	if !deleted {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted successfully"})
}

// GET /stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	uptime := time.Since(s.startTime).Seconds()
	stats := model.StatsResponse{
		Requests:      atomic.LoadInt64(&s.requests),
		Keys:          s.store.Count(),
		UptimeSeconds: int64(uptime),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) GetRequestCount() int64 {
	return atomic.LoadInt64(&s.requests)
}
