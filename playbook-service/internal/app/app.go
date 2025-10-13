package app

import (

)

type App struct {
	cfg *config.Config
	grpcServer *grpcserver.API
}

func New(cfg *config.Config, grpcServer *grpcserver.API) *App {
	playbookrepo := inmemory.NewInMemoryPlaybookRepo()
	playbookUsecase := playbookusecase.NewPlaybookUsecase(playbookrepo)
	grpcServer := grpcserver.NewAPI(cfg.GRPCServer, cfg.Server.Address, playbookUsecase)

	return &App{
		cfg: cfg,
		grpcServer: grpcServer,
	}
}

func (a *App) Run() error {
	return a.grpcServer.Run(context.Background())
}