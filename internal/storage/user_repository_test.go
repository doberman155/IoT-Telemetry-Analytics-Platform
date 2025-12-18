package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrInvalidEmail  = errors.New("invalid email")
	ErrDuplicateUser = errors.New("user already exists")
)

// MockUser структура для тестов
type MockUser struct {
	ID           uuid.UUID
	Email        string
	Name         string
	HashPassword string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// MockUserRepository имитирует БД для тестов
type MockUserRepository struct {
	users map[string]*MockUser
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*MockUser),
	}
}

func (m *MockUserRepository) CreateUser(ctx context.Context, user *MockUser) error {
	// Проверка на дублирование email
	for _, existingUser := range m.users {
		if existingUser.Email == user.Email {
			return ErrDuplicateUser
		}
	}

	// Проверка валидности email
	if user.Email == "" {
		return ErrInvalidEmail
	}

	m.users[user.ID.String()] = user
	return nil
}

func (m *MockUserRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (*MockUser, error) {
	if user, ok := m.users[userID.String()]; ok {
		return user, nil
	}
	return nil, ErrUserNotFound
}

func (m *MockUserRepository) GetUserByEmail(ctx context.Context, email string) (*MockUser, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, user *MockUser) error {
	if _, ok := m.users[user.ID.String()]; !ok {
		return ErrUserNotFound
	}
	user.UpdatedAt = time.Now()
	m.users[user.ID.String()] = user
	return nil
}

func (m *MockUserRepository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if _, ok := m.users[userID.String()]; !ok {
		return ErrUserNotFound
	}
	delete(m.users, userID.String())
	return nil
}

// TestCreateUser тестирует создание пользователя
func TestCreateUser(t *testing.T) {
	tests := []struct {
		name    string
		user    *MockUser
		wantErr bool
		errType error
	}{
		{
			name: "valid_user_creation",
			user: &MockUser{
				ID:           uuid.New(),
				Email:        "user1@example.com",
				Name:         "John Doe",
				HashPassword: "hashed_password_1",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
			wantErr: false,
		},
		{
			name: "empty_email",
			user: &MockUser{
				ID:           uuid.New(),
				Email:        "",
				Name:         "User",
				HashPassword: "password",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
			wantErr: true,
			errType: ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMockUserRepository()
			err := repo.CreateUser(context.Background(), tt.user)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errType, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestGetUserByID тестирует получение пользователя по ID
func TestGetUserByID(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	user := &MockUser{
		ID:           userID,
		Email:        "test@example.com",
		Name:         "Test User",
		HashPassword: "hashed",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	repo.users[userID.String()] = user

	t.Run("user_exists", func(t *testing.T) {
		retrieved, err := repo.GetUserByID(context.Background(), userID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, retrieved.Email)
		assert.Equal(t, user.ID, retrieved.ID)
	})

	t.Run("user_not_found", func(t *testing.T) {
		notFoundID := uuid.New()
		_, err := repo.GetUserByID(context.Background(), notFoundID)
		require.Error(t, err)
		assert.Equal(t, ErrUserNotFound, err)
	})
}

// TestGetUserByEmail тестирует получение пользователя по email
func TestGetUserByEmail(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	user := &MockUser{
		ID:           userID,
		Email:        "unique@example.com",
		Name:         "Test User",
		HashPassword: "hashed",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	repo.users[userID.String()] = user

	t.Run("found_by_email", func(t *testing.T) {
		retrieved, err := repo.GetUserByEmail(context.Background(), "unique@example.com")
		require.NoError(t, err)
		assert.Equal(t, user.ID, retrieved.ID)
		assert.Equal(t, user.Email, retrieved.Email)
	})

	t.Run("not_found", func(t *testing.T) {
		_, err := repo.GetUserByEmail(context.Background(), "nonexistent@example.com")
		require.Error(t, err)
		assert.Equal(t, ErrUserNotFound, err)
	})
}

// TestUpdateUser тестирует обновление пользователя
func TestUpdateUser(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	user := &MockUser{
		ID:           userID,
		Email:        "original@example.com",
		Name:         "Original Name",
		HashPassword: "hashed",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	repo.users[userID.String()] = user

	t.Run("update_success", func(t *testing.T) {
		user.Name = "Updated Name"
		err := repo.UpdateUser(context.Background(), user)
		require.NoError(t, err)

		updated, _ := repo.GetUserByID(context.Background(), userID)
		assert.Equal(t, "Updated Name", updated.Name)
	})

	t.Run("update_nonexistent", func(t *testing.T) {
		nonexistentUser := &MockUser{
			ID:    uuid.New(),
			Name:  "Ghost User",
			Email: "ghost@example.com",
		}

		err := repo.UpdateUser(context.Background(), nonexistentUser)
		require.Error(t, err)
		assert.Equal(t, ErrUserNotFound, err)
	})
}

// TestDeleteUser тестирует удаление пользователя
func TestDeleteUser(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	user := &MockUser{
		ID:    userID,
		Email: "delete@example.com",
		Name:  "To Delete",
	}

	repo.users[userID.String()] = user

	t.Run("delete_success", func(t *testing.T) {
		err := repo.DeleteUser(context.Background(), userID)
		require.NoError(t, err)

		_, err = repo.GetUserByID(context.Background(), userID)
		assert.Equal(t, ErrUserNotFound, err)
	})

	t.Run("delete_nonexistent", func(t *testing.T) {
		err := repo.DeleteUser(context.Background(), uuid.New())
		require.Error(t, err)
		assert.Equal(t, ErrUserNotFound, err)
	})
}

// TestDuplicateEmail тестирует дублирование email
func TestDuplicateEmail(t *testing.T) {
	repo := NewMockUserRepository()

	user1 := &MockUser{
		ID:    uuid.New(),
		Email: "duplicate@example.com",
		Name:  "User 1",
	}

	user2 := &MockUser{
		ID:    uuid.New(),
		Email: "duplicate@example.com",
		Name:  "User 2",
	}

	err := repo.CreateUser(context.Background(), user1)
	require.NoError(t, err)

	err = repo.CreateUser(context.Background(), user2)
	require.Error(t, err)
	assert.Equal(t, ErrDuplicateUser, err)
}

// TestBatchOperations тестирует массовые операции
func TestBatchOperations(t *testing.T) {
	repo := NewMockUserRepository()

	t.Run("create_multiple_users", func(t *testing.T) {
		for i := 0; i < 5; i++ {
			user := &MockUser{
				ID:    uuid.New(),
				Email: "user" + string(rune(i)) + "@example.com",
				Name:  "User " + string(rune(i)),
			}
			err := repo.CreateUser(context.Background(), user)
			require.NoError(t, err)
		}

		assert.Equal(t, 5, len(repo.users))
	})
}
