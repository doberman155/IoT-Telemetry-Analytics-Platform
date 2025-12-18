package auth

import (
	"context"
	"iot-platform/internal/storage"
	"log/slog"

	ssov1 "iot-platform/protos/gen/sso"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type serverAPI struct {
	ssov1.UnimplementedAuthCheckerServer
	storage *storage.Storage
	log     *slog.Logger
}

func Register(gRPC *grpc.Server, storage *storage.Storage, log *slog.Logger) {
	ssov1.RegisterAuthCheckerServer(gRPC, &serverAPI{
		storage: storage,
		log:     log,
	})
}

func (s *serverAPI) ValidateDeviceToken(
	ctx context.Context,
	req *ssov1.ValidateTokenRequest,
) (*ssov1.ValidateTokenResponse, error) {

	if req.GetToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "token is required")
	}

	device, err := s.storage.GetDeviceByToken(ctx, req.GetToken())

	if err != nil {
		if err.Error() == "device not found" {
			return &ssov1.ValidateTokenResponse{
				Valid: false,
			}, nil
		}

		s.log.Error("failed to get device by token", slog.Any("err", err))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &ssov1.ValidateTokenResponse{
		DeviceId: device.ID.String(),
		Valid:    true,
	}, nil
}
