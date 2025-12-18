package sso

import (
	"encoding/json"
	"iot-platform/internal/api/middleware"
	"iot-platform/internal/lib/jwt"
	"iot-platform/internal/model"
	"iot-platform/internal/storage"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type API struct {
	log     *slog.Logger
	storage *storage.Storage
}

func New(log *slog.Logger, storage *storage.Storage) *API {
	return &API{log: log, storage: storage}
}

func (a *API) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/register", a.RegisterUser)
	r.Post("/login", a.Login)
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth)

		r.Post("/devices", a.RegisterDevice)
	})
	return r
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type RegisterResponse struct {
	UserID string `json:"user_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type DeviceRegisterRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type DeviceRegisterResponse struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
}

func (a *API) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.log.Error("failed to decode request", slog.Any("err", err))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		a.log.Error("failed to generate password hash", slog.Any("err", err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	user := &model.User{
		Email: req.Email,
		Name:  req.Name,

		HashPassword: string(passHash),
	}

	if err := a.storage.CreateUser(r.Context(), user); err != nil {
		if err.Error() == "user with this email already exists" {
			a.log.Warn("registration failed: user exists", slog.String("email", req.Email))
			http.Error(w, "user with this email already exists", http.StatusConflict)
			return
		}

		a.log.Error("failed to create user", slog.Any("err", err))
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	a.log.Info("user registered", slog.String("id", user.ID.String()))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(RegisterResponse{
		UserID: user.ID.String(),
	})
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.log.Error("failed to decode login request", slog.Any("err", err))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	user, err := a.storage.GetUser(r.Context(), req.Email)
	if err != nil {
		a.log.Warn("login failed: user not found", slog.String("email", req.Email))
		http.Error(w, "ivalid email or password", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPassword), []byte(req.Password)); err != nil {
		a.log.Warn("login failed: invalid password", slog.String("email", req.Email))
		http.Error(w, "Ivalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := jwt.NewToken(user, time.Hour*24)
	if err != nil {
		a.log.Error("failed to generate token", slog.Any("err", err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	a.log.Info("user logged in", slog.String("id", user.ID.String()))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LoginResponse{Token: token})
}

func (a *API) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	var req DeviceRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.log.Error("failed to decode device request", slog.Any("err", err))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	userIDVal := r.Context().Value("user_id")
	userIDStr, ok := userIDVal.(string)
	if !ok || userIDStr == "" {
		a.log.Error("user_id not found in context")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		a.log.Error("invalid user_id format", slog.Any("err", err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	device := &model.Device{
		UserID: userID,
		Name:   req.Name,
		Type:   req.Type,
	}

	if err := a.storage.CreateDevice(r.Context(), device); err != nil {
		a.log.Error("failed to register device", slog.Any("err", err))
		http.Error(w, "failed to register device", http.StatusInternalServerError)
		return
	}

	a.log.Info("device registered", slog.String("id", device.ID.String()), slog.String("user_id", userIDStr))

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(DeviceRegisterResponse{
		DeviceID:    device.ID.String(),
		DeviceToken: device.Token,
	})
}
