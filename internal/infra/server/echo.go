package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo"
	"go.uber.org/fx"
	"mock/internal/infra/config"
)

type Param struct {
	fx.In
	Cfg *config.Server
	Lc  fx.Lifecycle
}

func newEcho() *echo.Echo {
	e := echo.New()

	e.Use(corsMiddleware)

	return e
}

func corsMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		headers := c.Response().Header()
		headers.Set(echo.HeaderAccessControlAllowOrigin, "*")
		headers.Set(echo.HeaderAccessControlAllowMethods, "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		headers.Set(echo.HeaderAccessControlAllowHeaders, "Origin,Content-Type,Accept,Authorization,SOAPAction,x-customer-status")

		if c.Request().Method == http.MethodOptions {
			return c.NoContent(http.StatusNoContent)
		}

		return next(c)
	}
}

func startEcho(e *echo.Echo, p Param) {
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			addr := fmt.Sprintf(":%d", p.Cfg.Port)

			go func() {
				if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
					e.Logger.Fatal(err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return e.Shutdown(ctx)
		},
	})
}

var Module = fx.Options(
	fx.Provide(newEcho),
	fx.Invoke(startEcho),
)
