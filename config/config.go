package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

const configFileName string = "config.yaml"

// Configuration структура конфига
type Configuration struct {
	App struct {
		ServerAddr               string `json:"server_addr"`
		ApkMetadataPath          string `json:"apk_metadata_path"`
		JwtAccessPrivateKeyPath  string `json:"jwt_access_private_key_path"`
		JwtAccessPublicKeyPath   string `json:"jwt_access_public_key_path"`
		JwtRefreshPrivateKeyPath string `json:"jwt_refresh_private_key_path"`
		JwtRefreshPublicKeyPath  string `json:"jwt_refresh_public_key_path"`
	} `json:"app"`
	SMTP struct {
		Host     string `json:"host"`
		Port     uint16 `json:"port"`
		From     string `json:"from"`
		Password string `json:"password"`
	} `json:"smtp"`
	Memcache struct {
		Addr string `json:"addr"`
	} `json:"memcache"`
	Db struct {
		DriverName         string `json:"driver_name"`
		ConnectionString   string `json:"connection_string"`
		MaxIdleConns       int    `json:"max_idle_conns"`
		MaxOpenConns       int    `json:"max_open_conns"`
		ConnMaxLifetimeSec int    `json:"conn_max_lifetime_sec"`
	} `json:"db"`
}

// ReadConfig читает файл настроек.
func ReadConfig() (Configuration, error) {
	var cfg Configuration
	body, err := os.ReadFile(configFileName)
	if err != nil {
		return Configuration{}, err
	}
	if err = yaml.Unmarshal(body, &cfg); err != nil {
		return Configuration{}, err
	}
	return cfg, nil
}
