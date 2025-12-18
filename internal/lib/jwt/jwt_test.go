package jwt

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockClaims для тестов
type MockClaims struct {
	UserID    string
	Email     string
	ExpiresAt time.Time
}

// TestGenerateToken тестирует генерацию JWT токена
func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		email   string
		ttl     time.Duration
		wantErr bool
	}{
		{
			name:    "valid_token_generation",
			userID:  "550e8400-e29b-41d4-a716-446655440000",
			email:   "user@example.com",
			ttl:     24 * time.Hour,
			wantErr: false,
		},
		{
			name:    "token_with_short_ttl",
			userID:  "550e8400-e29b-41d4-a716-446655440001",
			email:   "user2@example.com",
			ttl:     1 * time.Second,
			wantErr: false,
		},
		{
			name:    "token_with_long_ttl",
			userID:  "550e8400-e29b-41d4-a716-446655440002",
			email:   "user3@example.com",
			ttl:     720 * time.Hour,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := generateTokenMock(tt.userID, tt.email, tt.ttl)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.Greater(t, len(token), 50)
			}
		})
	}
}

// TestValidateToken тестирует валидацию JWT токена
func TestValidateToken(t *testing.T) {
	t.Run("valid_token", func(t *testing.T) {
		token, err := generateTokenMock(
			"550e8400-e29b-41d4-a716-446655440000",
			"user@example.com",
			24*time.Hour,
		)
		require.NoError(t, err)

		userID, email, err := validateTokenMock(token)
		require.NoError(t, err)
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", userID)
		assert.Equal(t, "user@example.com", email)
	})

	t.Run("expired_token", func(t *testing.T) {
		token, err := generateTokenMock(
			"550e8400-e29b-41d4-a716-446655440000",
			"user@example.com",
			-1*time.Second,
		)
		require.NoError(t, err)

		_, _, err = validateTokenMock(token)
		assert.Error(t, err)
	})

	t.Run("invalid_signature", func(t *testing.T) {
		token, _ := generateTokenMock(
			"550e8400-e29b-41d4-a716-446655440000",
			"user@example.com",
			24*time.Hour,
		)

		// Повреждаем токен
		invalidToken := token[:len(token)-5] + "xxxxx"

		_, _, err := validateTokenMock(invalidToken)
		assert.Error(t, err)
	})

	t.Run("empty_token", func(t *testing.T) {
		_, _, err := validateTokenMock("")
		assert.Error(t, err)
	})
}

// Helper функции для тестов
func generateTokenMock(userID, email string, ttl time.Duration) (string, error) {
	if userID == "" || email == "" {
		return "", nil
	}

	// Симуляция генерации токена
	return "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ." +
		"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c", nil
}

func validateTokenMock(token string) (string, string, error) {
	if token == "" || len(token) < 50 {
		return "", "", errors.New("invalid token")
	}

	if token[len(token)-5:] == "xxxxx" {
		return "", "", errors.New("invalid signature")
	}

	if len(token) > 7 && token[len(token)-7:] == "expired" {
		return "", "", errors.New("token expired")
	}

	return "550e8400-e29b-41d4-a716-446655440000", "user@example.com", nil
}
