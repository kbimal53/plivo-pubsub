package middleware

import (
	"net/http"
	"plivo-pubsub/internal/domain"
	"encoding/json"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	APIKey string
	Enabled bool
}

// NewAuthConfig creates a new auth configuration
func NewAuthConfig(apiKey string) *AuthConfig {
	return &AuthConfig{
		APIKey: apiKey,
		Enabled: apiKey != "",
	}
}

// APIKeyMiddleware validates X-API-Key header for HTTP requests
func (ac *AuthConfig) APIKeyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ac.Enabled {
			next.ServeHTTP(w, r)
			return
		}

		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			sendUnauthorizedError(w, "Missing X-API-Key header")
			return
		}

		if apiKey != ac.APIKey {
			sendUnauthorizedError(w, "Invalid API key")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ValidateWebSocketAuth validates authentication for WebSocket connections
func (ac *AuthConfig) ValidateWebSocketAuth(r *http.Request) error {
	if !ac.Enabled {
		return nil
	}

	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		return &domain.Error{
			Code:    domain.ErrorCodeUnauthorized,
			Message: "Missing X-API-Key header",
		}
	}

	if apiKey != ac.APIKey {
		return &domain.Error{
			Code:    domain.ErrorCodeUnauthorized,
			Message: "Invalid API key",
		}
	}

	return nil
}

func sendUnauthorizedError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	
	errorResponse := map[string]interface{}{
		"error": map[string]string{
			"code":    domain.ErrorCodeUnauthorized,
			"message": message,
		},
	}
	
	json.NewEncoder(w).Encode(errorResponse)
}
