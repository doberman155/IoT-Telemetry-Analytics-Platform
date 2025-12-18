package main

import (
	"context"
	"encoding/json"
	"iot-platform/internal/broker/kafka"
	ssov1 "iot-platform/protos/gen/sso"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type TelemetryRequest struct {
	Token string         `json:"token"`
	Data  map[string]any `json:"data"`
}

type KafkaMessage struct {
	DeviceID  string         `json:"device_id"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	kafkaBrokers := []string{"localhost:29092"}
	producer, err := kafka.NewProducer(kafkaBrokers, log)
	if err != nil {
		log.Error("failed to connect to kafka", slog.Any("err", err))
		os.Exit(1)
	}
	defer producer.Close()
	log.Info("Connected to Kafka")

	conn, err := grpc.NewClient("127.0.0.1:44044", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("failed to connect to SSO", slog.Any("err", err))
		os.Exit(1)
	}
	defer conn.Close()
	ssoClient := ssov1.NewAuthCheckerClient(conn)
	log.Info("Connected to SSO")

	r := chi.NewRouter()

	r.Post("/telemetry", func(w http.ResponseWriter, r *http.Request) {

		var req TelemetryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		// Валидация обязательных полей
		if req.Token == "" {
			http.Error(w, "token is required", http.StatusBadRequest)
			return
		}
		if len(req.Data) == 0 {
			http.Error(w, "data is required", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		resp, err := ssoClient.ValidateDeviceToken(ctx, &ssov1.ValidateTokenRequest{Token: req.Token})
		if err != nil {
			log.Error("grpc validation failed", slog.Any("err", err))
			http.Error(w, "validation service unavailable", http.StatusInternalServerError)
			return
		}

		if !resp.Valid {
			http.Error(w, "invalid device token", http.StatusUnauthorized)
			return
		}

		msg := KafkaMessage{
			DeviceID:  resp.DeviceId,
			Timestamp: time.Now(),
			Data:      req.Data,
		}

		msgBytes, _ := json.Marshal(msg)

		if err := producer.SendMessage("telemetry", msg.DeviceID, msgBytes); err != nil {
			log.Error("failed to send to kafka", slog.Any("err", err))
			http.Error(w, "failed to queue data", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"status":"queued"}`))
	})

	log.Info("Ingestion Server started on :8081")
	http.ListenAndServe(":8081", r)
}
