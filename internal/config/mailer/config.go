package mailer

import (
	"github.com/spf13/viper"
)

type Config struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
}

func Load() *Config {
	var cfg Config

	viper.BindEnv("mailer.username", "MAILER_USERNAME")
	viper.BindEnv("mailer.password", "MAILER_PASSWORD")

	if err := viper.Sub("mailer").Unmarshal(&cfg); err != nil {
		panic(err.Error())
	}

	cfg.Username = viper.GetString("mailer.username")
	cfg.Password = viper.GetString("mailer.password")

	return &cfg
}
