package config

import (
	"bytes"
	"os"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
	"go.uber.org/fx"
)

type appConfig struct {
	Db     Database `mapstructure:"db"`
	Server Server   `mapstructure:"server"`
}

type Server struct {
	Port int `mapstructure:"port"`
}

type Database struct {
	Addr     string `mapstructure:"addr"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
}

func initConfig() (*appConfig, error) {
	if _, err := os.Stat(".env"); err == nil {
		if err := gotenv.Load(".env"); err != nil {
			return nil, err
		}
	}

	v := viper.New()
	v.SetConfigType("yml")
	v.SetDefault("server.port", 8080)

	var cfg appConfig
	configFile, err := os.ReadFile("config.yml")
	if err != nil {
		return nil, err
	}

	if err := v.ReadConfig(bytes.NewBufferString(os.ExpandEnv(string(configFile)))); err != nil {
		return nil, err
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}

	return &cfg, nil
}

var Provide = fx.Provide(
	initConfig,
	func(c *appConfig) *Database { return &c.Db },
	func(c *appConfig) *Server { return &c.Server },
)
