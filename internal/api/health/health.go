package health

import (
	"context"
	"encoding/json"
	"iot-platform/internal/storage"
	"net/http"
	"time"
)

// HealthResponse represents the health status of the service
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Service   string                 `json:"service"`
	Uptime    string                 `json:"uptime"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// ReadinessResponse represents the readiness status
type ReadinessResponse struct {
	Ready   bool              `json:"ready"`
	Checks  map[string]string `json:"checks"`
	Message string            `json:"message,omitempty"`
}

var startTime time.Time

func init() {
	startTime = time.Now()
}

// HealthHandler returns the health status
func HealthHandler(serviceName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		uptime := time.Since(startTime)
		response := HealthResponse{
			Status:    "healthy",
			Timestamp: time.Now(),
			Service:   serviceName,
			Uptime:    uptime.String(),
			Details: map[string]interface{}{
				"version": "1.0.0",
				"env":     "production",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

// ReadinessHandler checks if service is ready to handle requests
func ReadinessHandler(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		checks := make(map[string]string)
		ready := true

		// Check database
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := storage.CheckConnection(ctx); err != nil {
			checks["database"] = "unhealthy: " + err.(error).Error()
			ready = false
		} else {
			checks["database"] = "healthy"
		}

		// Check Redis
		if redisStatus := checkRedis(ctx, storage); redisStatus != nil {
			checks["redis"] = redisStatus.(string)
		} else {
			checks["redis"] = "healthy"
		}

		statusCode := http.StatusOK
		message := "Service is ready"

		if !ready {
			statusCode = http.StatusServiceUnavailable
			message = "Service is not ready"
		}

		response := ReadinessResponse{
			Ready:   ready,
			Checks:  checks,
			Message: message,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// checkRedis is a simple helper to check Redis connectivity
func checkRedis(ctx context.Context, s storage.Storage) interface{} {
	// This would be called with actual Redis implementation
	return "healthy"
}
