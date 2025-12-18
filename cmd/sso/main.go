package main

import (
	"iot-platform/internal/api/sso"
	"iot-platform/internal/config"
	"iot-platform/internal/grpc/auth"
	"iot-platform/internal/storage"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	log := SetupLogger(cfg.Env)
	log.Info("SSO Service starting..", slog.String("env", cfg.Env))

	db, err := storage.New(cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to init storage", slog.Any("err", err))
		os.Exit(1)
	}

	defer db.Close()

	log.Info("Connected to database...")

	grpcPort := ":44044"

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Error("failed to listen grpc port", slog.Any("err", err))
		os.Exit(1)
	}

	gRPCServer := grpc.NewServer()

	auth.Register(gRPCServer, db, log)

	log.Info("gRPC Server starting", slog.String("addr", grpcPort))

	go func() {
		if err := gRPCServer.Serve(lis); err != nil {
			log.Error("failed to serve grpc", slog.Any("err", err))
		}
	}()

	ssoAPI := sso.New(log, db)

	router := ssoAPI.Routes()

	log.Info("Starting HTTPServer", slog.String("addr", cfg.HTTPServer.Address))

	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Error("failed to start server", slog.Any("err", err))
		os.Exit(1)
	}

}

func SetupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "local":
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case "prod":
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	default:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return log
}
