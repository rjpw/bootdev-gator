package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func Read() (Config, error) {

	var (
		configPath string
		config     Config
	)

	configPath, err := getConfigFilePath()

	if err == nil {

		configBytes, err := os.ReadFile(configPath)
		if err != nil {
			log.Fatal(err)
		}

		if jsonErr := json.Unmarshal(configBytes, &config); jsonErr != nil {
			log.Fatal(jsonErr)
		}

	}

	return config, nil

}

func SetUser(cfg *Config, user string) error {
	cfg.CurrentUsername = user
	return write(cfg)
}

func getConfigFilePath() (string, error) {

	dir, dirErr := os.UserHomeDir()
	if dirErr != nil && !errors.Is(dirErr, fs.ErrNotExist) {
		log.Fatal(dirErr)
	}

	if dirErr == nil {
		return filepath.Join(dir, configFileName), nil
	} else {
		return "", dirErr
	}

}

func write(cfg *Config) error {

	dir, dirErr := os.UserHomeDir()
	if dirErr != nil && !errors.Is(dirErr, fs.ErrNotExist) {
		log.Fatal(dirErr)
	}

	if dirErr != nil {
		return dirErr
	} else {

		configBytes, err := json.Marshal(cfg)
		if err != nil {
			return err
		}

		err = os.WriteFile(filepath.Join(dir, configFileName), configBytes, 0666)
		if err != nil {
			return err
		}
		return nil
	}

}
