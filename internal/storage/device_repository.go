package storage

import (
	"context"
	"errors"
	"fmt"
	"iot-platform/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) CreateDevice(ctx context.Context, device *model.Device) error {
	device.Token = uuid.New().String()

	query := `INSERT INTO devices (user_id, name, type, token)
			  VALUES ($1, $2, $3, $4)
			  RETURNING id, created_at, updated_at
			  `
	row := s.pool.QueryRow(ctx, query, device.UserID, device.Name, device.Type, device.Token)
	if err := row.Scan(&device.ID, &device.CreatedAt, &device.UpdatedAt); err != nil {
		return fmt.Errorf("error user_repository.CreateDevice: %w", err)
	}
	return nil
}

func (s *Storage) GetDeviceByToken(ctx context.Context, token string) (*model.Device, error) {
	query := `SELECT id, user_id, name, type, token, created_at, updated_at 
	          FROM devices WHERE token = $1`

	var device model.Device

	row := s.pool.QueryRow(ctx, query, token)

	err := row.Scan(&device.ID, &device.UserID, &device.Name, &device.Type,
		&device.Token, &device.CreatedAt, &device.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("device not found")
		}
		return nil, fmt.Errorf("error storage.GetDevice: %w", err)
	}

	return &device, nil
}
