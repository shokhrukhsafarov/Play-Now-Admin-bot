package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Telegram struct {
		BotTokenProd string `mapstructure:"bot_token_prod"`
		BotTokenTest string `mapstructure:"bot_token_test"`
		ClientBotTokenProd string `mapstructure:"client_bot_token_prod"`
		ClientBotTokenTest string `mapstructure:"client_bot_token_test"`
	}
	PostgresProd struct {
		Host           string `mapstructure:"host"`
		Port           int    `mapstructure:"port"`
		User           string `mapstructure:"user"`
		Password       string `mapstructure:"password"`
		DBName         string `mapstructure:"db_name"`
		MaxConnections int32  `mapstructure:"max_connections"`
	} `mapstructure:"postgres_prod"`
	PostgresTest struct {
		Host           string `mapstructure:"host"`
		Port           int    `mapstructure:"port"`
		User           string `mapstructure:"user"`
		Password       string `mapstructure:"password"`
		DBName         string `mapstructure:"db_name"`
		MaxConnections int32  `mapstructure:"max_connections"`
	} `mapstructure:"postgres_test"`

	// errors
	AuthError      string
	UnknownCommand string
}

func Init() (*Config, error) {
	if err := setUpViper(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := unmarshal(&cfg); err != nil {
		return nil, err
	}

	cfg.AuthError = "wrong in auth"
	cfg.UnknownCommand = "unknown command"

	// Override sensitive fields from environment variables
	if v := os.Getenv("BOT_TOKEN_PROD"); v != "" {
		cfg.Telegram.BotTokenProd = v
	}
	if v := os.Getenv("BOT_TOKEN_TEST"); v != "" {
		cfg.Telegram.BotTokenTest = v
	}
	if v := os.Getenv("CLIENT_BOT_TOKEN_PROD"); v != "" {
		cfg.Telegram.ClientBotTokenProd = v
	}
	if v := os.Getenv("CLIENT_BOT_TOKEN_TEST"); v != "" {
		cfg.Telegram.ClientBotTokenTest = v
	}

	if v := os.Getenv("POSTGRES_PROD_HOST"); v != "" {
		cfg.PostgresProd.Host = v
	}
	if v := os.Getenv("POSTGRES_PROD_USER"); v != "" {
		cfg.PostgresProd.User = v
	}
	if v := os.Getenv("POSTGRES_PROD_PASSWORD"); v != "" {
		cfg.PostgresProd.Password = v
	}
	if v := os.Getenv("POSTGRES_PROD_DB_NAME"); v != "" {
		cfg.PostgresProd.DBName = v
	}

	if v := os.Getenv("POSTGRES_TEST_HOST"); v != "" {
		cfg.PostgresTest.Host = v
	}
	if v := os.Getenv("POSTGRES_TEST_USER"); v != "" {
		cfg.PostgresTest.User = v
	}
	if v := os.Getenv("POSTGRES_TEST_PASSWORD"); v != "" {
		cfg.PostgresTest.Password = v
	}
	if v := os.Getenv("POSTGRES_TEST_DB_NAME"); v != "" {
		cfg.PostgresTest.DBName = v
	}

	return &cfg, nil
}

func unmarshal(cfg *Config) error {
	if err := viper.Unmarshal(&cfg); err != nil {
		return err
	}
	return nil
}

func setUpViper() error {
	viper.SetConfigName("config")
	viper.AddConfigPath("./config/")
	viper.SetConfigType("yaml")

	return viper.ReadInConfig()
}
