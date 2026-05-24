package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Strategy string      `yaml:"strategy"`
	Data     DataConfig  `yaml:"data"`
	Kafka    KafkaConfig `yaml:"kafka"`
	Redis    RedisConfig `yaml:"redis"`
}

type DataConfig struct {
	InputFile string `yaml:"input_file"`
	Limit     int    `yaml:"limit"`
}

type KafkaConfig struct {
	Broker string `yaml:"broker"`
	Topic  string `yaml:"topic"`
}

type RedisConfig struct {
	Addr string `yaml:"addr"`
	Key  string `yaml:"key"`
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
