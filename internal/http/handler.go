package http

import (
	"encoding/json"
	"net/http"
	"plivo-pubsub/internal/domain"
	"plivo-pubsub/pkg/pubsub"

	"github.com/gorilla/mux"
)

// Handler handles HTTP REST API requests
type Handler struct {
	pubsub *pubsub.PubSub
}

// NewHandler creates a new HTTP handler
func NewHandler(ps *pubsub.PubSub) *Handler {
	return &Handler{
		pubsub: ps,
	}
}

// CreateTopic handles POST /topics
func (h *Handler) CreateTopic(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateTopicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	
	if err := h.pubsub.CreateTopic(req.Name); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	response := domain.CreateTopicResponse{
		Status: "created",
		Topic:  req.Name,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// DeleteTopic handles DELETE /topics/{name}
func (h *Handler) DeleteTopic(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	
	if name == "" {
		http.Error(w, "topic name is required", http.StatusBadRequest)
		return
	}
	
	if err := h.pubsub.DeleteTopic(name); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	response := domain.DeleteTopicResponse{
		Status: "deleted",
		Topic:  name,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetTopics handles GET /topics
func (h *Handler) GetTopics(w http.ResponseWriter, r *http.Request) {
	topics := h.pubsub.GetTopics()
	
	response := domain.TopicsResponse{
		Topics: topics,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetHealth handles GET /health
func (h *Handler) GetHealth(w http.ResponseWriter, r *http.Request) {
	health := h.pubsub.GetHealth()
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(health)
}

// GetStats handles GET /stats
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := h.pubsub.GetStats()
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// SetupRoutes sets up HTTP routes
func (h *Handler) SetupRoutes() *mux.Router {
	router := mux.NewRouter()
	
	// Topic management
	router.HandleFunc("/topics", h.CreateTopic).Methods("POST")
	router.HandleFunc("/topics/{name}", h.DeleteTopic).Methods("DELETE")
	router.HandleFunc("/topics", h.GetTopics).Methods("GET")
	
	// Health and stats
	router.HandleFunc("/health", h.GetHealth).Methods("GET")
	router.HandleFunc("/stats", h.GetStats).Methods("GET")
	
	return router
}
