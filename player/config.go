package player

import (
	"os"
	"path/filepath"

	"github.com/kirsle/configdir"
	"github.com/saffage/go-ini"
)

var (
	AppConfigPath = configdir.LocalConfig("mfp-cli")
	AppConfig     = DefaultConfig()

	configFilePath = filepath.Join(AppConfigPath, "config.ini")
)

type PlayerConfig struct {
	Volume int `ini:"volume"`
}

type Config struct {
	Player PlayerConfig `ini:"player"`
}

func DefaultConfig() Config {
	return Config{
		Player: PlayerConfig{
			Volume: 35,
		},
	}
}

func InitConfigDir() error {
	if err := configdir.MakePath(AppConfigPath); err != nil {
		return err
	}

	return nil
}

func ReadOrCreateConfig() error {
	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		return SaveConfig()
	}

	file, err := os.Open(configFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := ini.NewDecoder(file)
	if err := decoder.Decode(&AppConfig); err != nil {
		return err
	}

	return nil
}

func SaveConfig() error {
	file, err := os.Create(configFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := ini.NewEncoder(file)
	if err := encoder.Encode(&AppConfig); err != nil {
		return err
	}

	return nil
}
