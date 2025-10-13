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

	log *zap.Logger

	PlaybookUsecase PlaybookUsecase
}

func NewAPI(cfg config.GRPCServer, addr string, log *zap.Logger, pu PlaybookUsecase) *API {
	return &API{
		cfg:  cfg.Server.GRPCServer,
		addr: fmt.Sprintf(serverIPAddress, cfg.Server.GRPCServer.Port),
		log:  log,

		fileUsecase: fileUsecase,
	}
}
