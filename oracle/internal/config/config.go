package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env string `env:"ENV"`

	CMCkey       string `env:"COINMARKETCAP_API" env-required:"true"`
	CoinGeckoKey string `env:"COINGECKO_API" env-required:"true"`
}

func load() (*Config, error) {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		fmt.Println(err.Error())
	}

	return &cfg, nil
}

func MustLoad() *Config {
	cfg, err := load()

	if err != nil {
		panic(err.Error())
	}

	return cfg
}
