package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	RPC       RPCConfig       `yaml:"rpc"`
	Contracts ContractsConfig `yaml:"contracts"`
}

type ServerConfig struct {
	Port         string `yaml:"port"`
	ReadTimeout  int    `yaml:"readTimeout"`
	WriteTimeout int    `yaml:"writeTimeout"`
}

type RPCConfig struct {
	URL     string `yaml:"url"`
	ChainID int64  `yaml:"chainId"`
}

type ContractsConfig struct {
	FactoryAddress string `yaml:"factoryAddress"`
}

func Load(env string) (*Config, error) {
	configPath := filepath.Join("config", env+".yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("config file not found: %s", configPath)
	}

	// 환경 변수 치환
	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// 환경 변수로 오버라이드
	if rpcURL := os.Getenv("RPC_URL"); rpcURL != "" {
		cfg.RPC.URL = rpcURL
	}
	if factoryAddr := os.Getenv("FACTORY_ADDRESS"); factoryAddr != "" {
		cfg.Contracts.FactoryAddress = factoryAddr
	}
	if port := os.Getenv("PORT"); port != "" {
		cfg.Server.Port = port
	}

	return &cfg, nil
}
