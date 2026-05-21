package db

import (
	"context"
	"github.com/go-pg/pg/v10"
	"go.uber.org/fx"
	"mock/internal/infra/config"
)

type Param struct {
	fx.In
	DatabaseConfig *config.Database
	Lc             fx.Lifecycle
}

func initDB(p Param) (*pg.DB, error) {

	dsn := &pg.Options{
		Addr:     p.DatabaseConfig.Addr,
		User:     p.DatabaseConfig.Username,
		Password: p.DatabaseConfig.Password,
		Database: p.DatabaseConfig.Database,
	}

	db := pg.Connect(dsn)

	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {

			if err := db.Ping(ctx); err != nil {
				return err
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			db.Close()
			return nil
		},
	})

	return db, nil
}

var Provide = fx.Provide(
	initDB,
)
