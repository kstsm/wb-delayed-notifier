package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server   Server
	Postgres Postgres
	Redis    Redis
	RabbitMQ RabbitMQ
	Telegram TelegramConfig
}

type Server struct {
	Host string
	Port int
}

type Postgres struct {
	Username string
	Password string
	Host     string
	Port     string
	DBName   string
	SSLMode  string
}

type Redis struct {
	Address string
	DB      int
}

type RabbitMQ struct {
	DSN       string
	QueueName string
}

type TelegramConfig struct {
	BotToken string
}

func GetConfig() Config {
	viper.SetConfigFile(".env")

	err := viper.ReadInConfig()
	if err != nil {
		panic("Failed to read .env file: " + err.Error())
	}

	return Config{
		Server: Server{
			Host: viper.GetString("SRV_HOST"),
			Port: viper.GetInt("SRV_PORT"),
		},
		Postgres: Postgres{
			Username: viper.GetString("POSTGRES_USER"),
			Password: viper.GetString("POSTGRES_PASSWORD"),
			Host:     viper.GetString("POSTGRES_HOST"),
			Port:     viper.GetString("POSTGRES_PORT"),
			DBName:   viper.GetString("POSTGRES_DB"),
		},
		Redis: Redis{
			Address: viper.GetString("REDIS_ADDRESS"),
			DB:      viper.GetInt("REDIS_DB"),
		},
		RabbitMQ: RabbitMQ{
			DSN:       viper.GetString("RABBITMQ_DSN"),
			QueueName: viper.GetString("RABBITMQ_QUEUE"),
		},
		Telegram: TelegramConfig{
			BotToken: viper.GetString("TELEGRAM_BOT_TOKEN"),
		},
	}
}
