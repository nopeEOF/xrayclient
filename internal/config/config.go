package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Xray    XrayConfig    `yaml:"xray"`
	DB      string        `yaml:"db"`
	Service ServiceConfig `yaml:"service"`
}

type XrayConfig struct {
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	InboundTag string `yaml:"inbound_tag"`
	Domain     string `yaml:"domain"`
}

type ServiceConfig struct {
	RefreshTime int `yaml:"refresh_time"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
