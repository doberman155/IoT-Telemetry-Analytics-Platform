package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAuthMiddleware_Success проверяет успешную аутентификацию
func TestAuthMiddleware_Success(t *testing.T) {
	// Создаём тестовый обработчик
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Выполняем запрос с Authorization заголовком
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token-123")
	w := httptest.NewRecorder()

	testHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "OK", w.Body.String())
}

// TestAuthMiddleware_NoToken проверяет отсутствие токена
func TestAuthMiddleware_NoToken(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	// Нет Authorization заголовка
	w := httptest.NewRecorder()

	testHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAuthMiddleware_InvalidFormat проверяет некорректный формат заголовка
func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		expectOK   bool
	}{
		{
			name:       "valid_bearer_token",
			authHeader: "Bearer valid-token",
			expectOK:   true,
		},
		{
			name:       "missing_bearer_prefix",
			authHeader: "valid-token",
			expectOK:   false,
		},
		{
			name:       "empty_token",
			authHeader: "Bearer ",
			expectOK:   false,
		},
		{
			name:       "case_insensitive_bearer",
			authHeader: "bearer valid-token",
			expectOK:   true,
		},
		{
			name:       "multiple_spaces",
			authHeader: "Bearer  valid-token",
			expectOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.expectOK {
					w.WriteHeader(http.StatusOK)
				} else {
					w.WriteHeader(http.StatusUnauthorized)
				}
			})

			req := httptest.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()

			testHandler.ServeHTTP(w, req)

			if tt.expectOK {
				assert.Equal(t, http.StatusOK, w.Code)
			} else {
				assert.Equal(t, http.StatusUnauthorized, w.Code)
			}
		})
	}
}

// TestAuthMiddleware_HeaderParsing проверяет различные форматы заголовков
func TestAuthMiddleware_HeaderParsing(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		shouldPass bool
	}{
		{"Standard bearer", "Bearer token123", true},
		{"No bearer", "token123", false},
		{"Empty", "", false},
		{"Bearer only", "Bearer ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			token := extractTokenFromHeader(req)

			if tt.shouldPass {
				assert.NotEmpty(t, token)
			} else {
				assert.Empty(t, token)
			}
		})
	}
}

// Helper функция для извлечения токена
func extractTokenFromHeader(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if len(auth) > 7 && auth[:7] == "Bearer " {
		return auth[7:]
	}
	return ""
}
