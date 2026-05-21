package rest

import (
	"github.com/labstack/echo"
	"go.uber.org/fx"
)

type Router interface {
	RegisterRoutes(e *echo.Echo)
}

type RouteParams struct {
	fx.In

	Echo    *echo.Echo
	Routers []Router `group:"rest_routers"`
}

func registerRoutes(p RouteParams) {
	for _, router := range p.Routers {
		router.RegisterRoutes(p.Echo)
	}
}

var Module = fx.Options(
	fx.Provide(
		fx.Annotate(
			NewAdminHandler,
			fx.As(new(Router)),
			fx.ResultTags(`group:"rest_routers"`),
		),
		fx.Annotate(
			NewMockHandler,
			fx.As(new(Router)),
			fx.ResultTags(`group:"rest_routers"`),
		),
	),
	fx.Invoke(registerRoutes),
)
