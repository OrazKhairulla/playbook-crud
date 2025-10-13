package server

import (
	"fmt"

	"github.com/OrazKhairulla/playbook-crud/playbook-service/config"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type API struct {
	server *grpc.Server
	cfg    config.GRPCServer
	addr   string

	// log *zap.Logger

	PlaybookUsecase PlaybookUsecase
}
// log *zap.Logger, meanwhile, is commented out in the struct definition above.
func NewAPI(cfg config.GRPCServer, addr string, pu PlaybookUsecase) *API {
	return &API{
		cfg:  cfg.Server.GRPCServer,
		addr: fmt.Sprintf(serverIPAddress, cfg.Server.GRPCServer.Port),
		// log:  log,

		fileUsecase: fileUsecase,
	}
}

func (a *API) Run(ctx context.Context) error {
	return a.run(ctx)
}

func (a *API) run(ctx context.Context) error {
	a.server = grpc.NewServer(a.setOptions(ctx)...)

	svc.RegisterPlaybookServiceServer(a.server, frontend.NewFile(a.fileUsecase, a.log))

	reflection.Register(a.server)

	// a.log.Info("Service started",
	// 	zap.String("protocol", "gRPC"),
	// 	zap.String("address", a.addr),
	// )

	listener, err := net.Listen("tcp", a.addr)
	if err != nil {
		a.log.Error("Failed to create listener", zap.Error(err))
		return fmt.Errorf("failed to create listener: %w", err)
	}

	err = a.server.Serve(listener)
	if err != nil {
		a.log.Error("gRPC server failed", zap.Error(err))
		return fmt.Errorf("failed to serve grpc: %w", err)
	}

	return nil
}
