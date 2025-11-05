package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Keycloak KeycloakConfig `mapstructure:"keycloak"`
	Redis    RedisConfig    `mapstructure:"redis"`
}

type KeycloakConfig struct {
	URL      string `mapstructure:"url"`
	ClientID string `mapstructure:"client_id"`
	Secret   string `mapstructure:"secret"`
	Realm    string `mapstructure:"realm"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

func Load() *Config {
	viper.SetDefault("keycloak.url", "http://keycloak:8080")
	viper.SetDefault("keycloak.client_id", "backend-auth")
	viper.SetDefault("keycloak.secret", "Y2MCU5BjY8tzCajrWtFLKTINH7kffiHG")
	viper.SetDefault("keycloak.realm", "reports-realm")

	viper.SetDefault("redis.host", "redis")
	viper.SetDefault("redis.port", "6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	viper.AutomaticEnv()
	viper.SetEnvPrefix("")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		panic(err)
	}

	return &config
}
