package config

import (
	"flag"
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Token    TokenConfig    `yaml:"token"`
	Server   ServerConfig   `yaml:"server"`
	Logger   LoggerConfig   `yaml:"logger"`
}

type DatabaseConfig struct {
	Database string `yaml:"database"`
	User     string `yaml:"user"`
	Pass     string `yaml:"pass"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
}

type TokenConfig struct {
	Secret string `yaml:"secret"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
}

type LoggerConfig struct {
	LogLevel string `yaml:"log_level"`
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Host,
		c.Port,
		c.User,
		c.Pass,
		c.Database,
	)
}

var (
	defaultConfigPath string = "config.yaml"
	configPath        *string
)

func init() {
	configPath = flag.String("config", defaultConfigPath, "path to config path")
}

func GetConfig() *Config {
	data := loadConfig(*configPath)

	var config Config

	err := yaml.Unmarshal(data, &config)

	fmt.Printf("logger: %#v\n", config.Logger)
	fmt.Printf("db: %#v\n", config.Database)

	if err != nil {
		log.Fatal("config are not set")
	}

	return &config
}

func loadConfig(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to read from config file err: %v", err)
		return nil
	}

	return data
}
