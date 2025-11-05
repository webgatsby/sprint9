package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	ClickHouse ClickHouseConfig `mapstructure:"clickhouse"`
	S3         S3Config         `mapstructure:"s3"`
	CDN        CDNConfig        `mapstructure:"cdn"`
}

type ClickHouseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type S3Config struct {
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	BucketName      string `mapstructure:"bucket_name"`
	Region          string `mapstructure:"region"`
	UseSSL          bool   `mapstructure:"use_ssl"`
}

type CDNConfig struct {
	Host string `mapstructure:"host"`
}

func Load() *Config {
	viper.SetDefault("clickhouse.host", "olap_db")
	viper.SetDefault("clickhouse.port", 9000)
	viper.SetDefault("clickhouse.database", "default")
	viper.SetDefault("clickhouse.username", "default")
	viper.SetDefault("clickhouse.password", "")

	viper.SetDefault("s3.endpoint", "minio:9000")
	viper.SetDefault("s3.access_key_id", "minio_user")
	viper.SetDefault("s3.secret_access_key", "minio_password")
	viper.SetDefault("s3.bucket_name", "reports")
	viper.SetDefault("s3.region", "us-east-1")
	viper.SetDefault("s3.use_ssl", false)

	viper.SetDefault("cdn.host", "localhost:8888")

	viper.AutomaticEnv()
	viper.SetEnvPrefix("")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		panic(err)
	}

	return &config
}
