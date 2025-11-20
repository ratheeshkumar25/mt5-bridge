package config

import "github.com/spf13/viper"

type Config struct {
	Port          string   `mapstructure:"PORT"`
	ServiceAPIKey string   `mapstructure:"SERVICE_API_KEY"`
	Gateways      []string `mapstructure:"GATEWAYS"`
}

func LoadConfig() (*Config, error) {
	//Load configuration from .env file
	var config Config

	//set the file name of the configurations file
	viper.SetConfigFile(".env")

	viper.SetConfigType("env")

	viper.AutomaticEnv()

	// Read the configuration file
	if err := viper.ReadInConfig(); err != nil {
		//if no env file found, continue with env variables
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}
	// Set default values
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil

}
