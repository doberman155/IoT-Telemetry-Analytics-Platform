package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"iot-platform/internal/broker/kafka"
	"iot-platform/internal/storage/clickhouse"
	"iot-platform/internal/storage/redis"
)

type KafkaMessage struct {
	DeviceID  string         `json:"device_id"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	log.Info("Processor Service starting...")

	redisClient, err := redis.New("localhost:6379")
	if err != nil {
		log.Error("failed to connect to redis", slog.Any("err", err))
		os.Exit(1)
	}
	log.Info("Connected to Redis")

	chClient, err := clickhouse.New("localhost:9000")
	if err != nil {
		log.Error("failed to connect to clickhouse", slog.Any("err", err))
		os.Exit(1)
	}
	log.Info("Connected to ClickHouse")

	brokers := []string{"localhost:29092"}
	groupID := "iot-processor-group"

	consumerGroup, err := kafka.NewConsumerGroup(brokers, groupID, log)
	if err != nil {
		log.Error("failed to create kafka consumer", slog.Any("err", err))
		os.Exit(1)
	}
	defer consumerGroup.Close()
	log.Info("Connected to Kafka Consumer")

	handler := &kafka.ConsumerGroupHandler{
		ProcessFunc: func(msgBytes []byte) error {
			var msg KafkaMessage
			if err := json.Unmarshal(msgBytes, &msg); err != nil {
				log.Error("bad json from kafka", slog.Any("err", err))
				return nil
			}

			ctx := context.Background()

			if err := redisClient.SaveLastState(ctx, msg.DeviceID, msgBytes); err != nil {
				log.Error("redis save failed", slog.Any("err", err))
			}

			if err := chClient.Save(ctx, msg.DeviceID, msg.Timestamp, msg.Data); err != nil {
				log.Error("clickhouse save failed", slog.Any("err", err))
			}

			log.Info("Saved message", slog.String("device_id", msg.DeviceID))
			return nil
		},
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		for {
			if err := consumerGroup.Consume(ctx, []string{"telemetry"}, handler); err != nil {
				log.Error("error from consumer", slog.Any("err", err))
				time.Sleep(2 * time.Second)
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()

	log.Info("Waiting for messages...")
	<-ctx.Done()
	log.Info("Processor stopped")
}
