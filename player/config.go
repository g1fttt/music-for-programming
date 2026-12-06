package player

import (
	"os"
	"path/filepath"

	"github.com/kirsle/configdir"
	"github.com/saffage/go-ini"
)

var (
	configPath = configdir.LocalConfig("mfp-cli")
	configFile = filepath.Join(configPath, "config.ini")

	AppConfig = DefaultConfig()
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

func ReadOrCreateConfig() error {
	if err := configdir.MakePath(configPath); err != nil {
		return err
	}

	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return SaveConfig()
	}

	file, err := os.Open(configFile)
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
	file, err := os.Create(configFile)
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
