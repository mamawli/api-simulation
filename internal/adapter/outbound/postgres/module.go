package postgres

import (
	"go.uber.org/fx"
	"mock/internal/port"
)

var Module = fx.Options(
	fx.Provide(
		NewStorage,
		func(s *Storage) port.Storage { return s },
		func(s *Storage) port.ManagementStorage { return s },
		func(s *Storage) port.RequestLogStorage { return s },
	),
)
