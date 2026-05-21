package main

import (
	"go.uber.org/fx"
	"mock/internal/adapter/inbound/rest"
	"mock/internal/adapter/outbound/postgres"
	"mock/internal/application"
	"mock/internal/infra/config"
	"mock/internal/infra/db"
	"mock/internal/infra/server"
)

func main() {
	fx.New(
		config.Provide,
		db.Provide,
		postgres.Module,
		application.Module,
		server.Module,
		rest.Module,
	).Run()
}
