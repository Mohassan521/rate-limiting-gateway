package handler

import (
	"Mohassan521/rate-limiting-gateway/internal/domain"
	"Mohassan521/rate-limiting-gateway/internal/storage"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type AdminHandler struct {
	rulestore *storage.RuleStore
}


func NewAdminHandler(rulestore *storage.RuleStore) *AdminHandler {
	return &AdminHandler{rulestore: rulestore}
}


func(h *AdminHandler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return 
	}

	// Validate
	if req.Route == "" {
		http.Error(w, "Route is required", http.StatusBadRequest)
		return
	}
	if req.Limit <= 0 {
		http.Error(w, "Limit must be positive", http.StatusBadRequest)
		return
	}
	if req.Window <= 0 {
		http.Error(w, "Window must be positive", http.StatusBadRequest)
		return
	}
	if req.Algorithm != domain.TokenBucket && req.Algorithm != domain.SlidingWindow {
		http.Error(w, "Invalid algorithm", http.StatusBadRequest)
		return
	}

	// Create rule
	rule := &domain.RateLimitRule{
		ID:        uuid.New().String(),
		Route:     req.Route,
		Algorithm: req.Algorithm,
		Limit:     req.Limit,
		Window:    time.Duration(req.Window) * time.Second,
		PerIP:     req.PerIP,
		PerUser:   req.PerUser,
		Enabled:   true,
		CreatedAt: time.Now(),
	}

	if err := h.rulestore.SaveRule(r.Context(), rule); err != nil {
		http.Error(w, "Failed to save rule", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Rule created successfully",
		"rule":    rule,
	})
}


func(h *AdminHandler) GetRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.rulestore.GetAllRules(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch rules", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rules": rules,
		"total": len(rules),
	})
}


func(h *AdminHandler) GetRule(w http.ResponseWriter, r *http.Request) {
	route := r.PathValue("route")
	if route == "" {
		http.Error(w, "Route parameter required", http.StatusBadRequest)
		return
	}


	rule, err := h.rulestore.GetRule(r.Context(), route)
	if err == domain.ErrRuleNotFound {
		http.Error(w, "Rule not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to fetch rule", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rule)
}

// DeleteRule deletes a rule
func (h *AdminHandler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	route := r.PathValue("route")
	if route == "" {
		http.Error(w, "Route parameter required", http.StatusBadRequest)
		return
	}

	if err := h.rulestore.DeleteRule(r.Context(), route); err != nil {
		http.Error(w, "Failed to delete rule", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Rule deleted successfully",
	})
}


// ToggleRule enables/disables a rule
func (h *AdminHandler) ToggleRule(w http.ResponseWriter, r *http.Request) {
	route := r.PathValue("route")
	
	rule, err := h.rulestore.GetRule(r.Context(), route)
	if err == domain.ErrRuleNotFound {
		http.Error(w, "Rule not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to fetch rule", http.StatusInternalServerError)
		return
	}

	// Toggle enabled status
	rule.Enabled = !rule.Enabled

	if err := h.rulestore.SaveRule(r.Context(), rule); err != nil {
		http.Error(w, "Failed to update rule", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Rule toggled successfully",
		"enabled": rule.Enabled,
	})
}