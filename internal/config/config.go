package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
)

type Config struct {
	Db_url            string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
	Connection_string string `json:"connection_string"`
}

const configFileName = ".gatorconfig.json"

func GetConfigFilePath() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	if configFileName != "" {
		return filepath.Join(u.HomeDir, ".gatorconfig.json"), nil
	}
	return "", fmt.Errorf("config file name is null")
}

func write(cfg *Config) error {
	configFilePath, err := GetConfigFilePath()
	if err != nil {
		return fmt.Errorf("write error, %w", err)
	}
	configFileValue, err := os.ReadFile(configFilePath)
	if err != nil {
		return fmt.Errorf("write error, %w", err)
	}
	err = json.Unmarshal(configFileValue, cfg)
	if err != nil {
		return fmt.Errorf("write error, %w", err)
	}
	return nil
}

func Read() (Config, error) {
	cfg := new(Config)
	err := write(cfg)
	if err != nil {
		return *cfg, fmt.Errorf("Read error, %w", err)
	}
	return *cfg, nil
}
