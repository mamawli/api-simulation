package application

import (
	"go.uber.org/fx"
	"mock/internal/application/service/engine"
	"mock/internal/application/service/management"
	requestlog "mock/internal/application/service/requestlog"
)

var Module = fx.Options(
	fx.Provide(
		engine.NewEngine,
		management.NewManagementService,
		requestlog.NewService,
	),
)
