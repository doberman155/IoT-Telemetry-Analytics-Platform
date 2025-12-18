package storage

import (
	"context"
	"errors"
	"fmt"
	"iot-platform/internal/model"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Storage) CreateUser(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (name, email, hash_password)
			  VALUES ($1, $2, $3)
			  RETURNING id, created_at, updated_at
			  `

	row := s.pool.QueryRow(ctx, query, user.Name, user.Email, user.HashPassword)
	err := row.Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("user with this email already exists")
		}
		return fmt.Errorf("error storage.CreateUser: %w", err)
	}
	return nil
}

func (s *Storage) GetUser(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, hash_password FROM users WHERE email = $1`

	var user model.User

	row := s.pool.QueryRow(ctx, query, email)
	err := row.Scan(&user.ID, &user.Email, &user.HashPassword)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("error storage.GetUser: %w", err)
	}

	return &user, nil
}
