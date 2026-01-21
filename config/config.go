package config

import (
	"fmt"
	"os"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Auth   AuthConfig   `mapstructure:"auth"`
	ACL    ACLConfig    `mapstructure:"acl"`
	Store  StoreConfig  `mapstructure:"store"`
}

type ServerConfig struct {
	Host            string   `mapstructure:"host"`
	Port            int      `mapstructure:"port"`
	WSHost          string   `mapstructure:"ws_host"`
	WSPort          int      `mapstructure:"ws_port"`
	TLSConfig       TLSConfig `mapstructure:"tls"`
	MaxConnections  int      `mapstructure:"max_connections"`
	MaxMessageSize  int      `mapstructure:"max_message_size"`
	SessionTimeout  int      `mapstructure:"session_timeout"`
	KeepAlive       int      `mapstructure:"keep_alive"`
}

type TLSConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	CertFile   string `mapstructure:"cert_file"`
	KeyFile    string `mapstructure:"key_file"`
	CAFile     string `mapstructure:"ca_file"`
	VerifyPeer bool   `mapstructure:"verify_peer"`
}

type AuthConfig struct {
	Enabled   bool     `mapstructure:"enabled"`
	Type      string   `mapstructure:"type"`
	UsersFile string   `mapstructure:"users_file"`
	JWTSecret string   `mapstructure:"jwt_secret"`
}

type ACLConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	PolicyFile string `mapstructure:"policy_file"`
}

type StoreConfig struct {
	Type      string `mapstructure:"type"`
	Path      string `mapstructure:"path"`
	Host      string `mapstructure:"host"`
	Port      int    `mapstructure:"port"`
	Database  string `mapstructure:"database"`
	Username  string `mapstructure:"password"`
}

var (
	instance *Config
	once     sync.Once
)

func Load(configPath string) (*Config, error) {
	var err error
	once.Do(func() {
		v := viper.New()
		v.SetConfigFile(configPath)
		v.SetConfigType("yaml")
		
		v.SetDefault("server.host", "0.0.0.0")
		v.SetDefault("server.port", 1883)
		v.SetDefault("server.ws_host", "0.0.0.0")
		v.SetDefault("server.ws_port", 8080)
		v.SetDefault("server.max_connections", 1000)
		v.SetDefault("server.max_message_size", 268435456)
		v.SetDefault("server.session_timeout", 3600)
		v.SetDefault("server.keep_alive", 60)
		v.SetDefault("server.tls.enabled", false)
		v.SetDefault("auth.enabled", false)
		v.SetDefault("auth.type", "file")
		v.SetDefault("acl.enabled", false)
		v.SetDefault("store.type", "memory")

		if err = v.ReadInConfig(); err != nil {
			return
		}

		instance = &Config{}
		err = v.Unmarshal(instance)
	})

	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return instance, nil
}

func Get() *Config {
	if instance == nil {
		fmt.Println("Config not loaded, using defaults")
		instance = &Config{
			Server: ServerConfig{
				Host:           "0.0.0.0",
				Port:           1883,
				WSHost:         "0.0.0.0",
				WSPort:         8080,
				MaxConnections: 1000,
				MaxMessageSize: 268435456,
				SessionTimeout: 3600,
				KeepAlive:      60,
			},
			Auth: AuthConfig{
				Enabled: false,
			},
			ACL: ACLConfig{
				Enabled: false,
			},
			Store: StoreConfig{
				Type: "memory",
			},
		}
	}
	return instance
}

func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	if c.Server.WSPort < 1 || c.Server.WSPort > 65535 {
		return fmt.Errorf("invalid websocket port: %d", c.Server.WSPort)
	}
	if c.Auth.Enabled && c.Auth.Type == "file" {
		if _, err := os.Stat(c.Auth.UsersFile); os.IsNotExist(err) {
			return fmt.Errorf("auth users file not found: %s", c.Auth.UsersFile)
		}
	}
	if c.ACL.Enabled {
		if _, err := os.Stat(c.ACL.PolicyFile); os.IsNotExist(err) {
			return fmt.Errorf("acl policy file not found: %s", c.ACL.PolicyFile)
		}
	}
	return nil
}
