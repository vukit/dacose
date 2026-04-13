package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Server Server `json:"server"`
	Kafka  Kafka  `json:"kafka"`
	Users  []User `json:"users"`
}

type Server struct {
	Address        string `json:"address"`
	Protocol       string `json:"protocol"`
	TLSCertificate string `json:"tls_certificate"`
	TLSPrivateKey  string `json:"tls_private_key"`
}

type Kafka struct {
	Address string `json:"address"`
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func New(filename *string) (cfg *Config, err error) {
	cfg = &Config{}

	defer func() {
		if recoveryMessage := recover(); recoveryMessage != nil {
			err = fmt.Errorf("[FATAL] %s", recoveryMessage)
		}
	}()

	jsonData, err := os.ReadFile(*filename)
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(jsonData, &cfg)
	if err != nil {
		panic(fmt.Errorf("%s: %v", *filename, err))
	}

	return cfg, nil
}

func (config *Config) GetUsers() (users map[string]string) {
	users = make(map[string]string, len(config.Users))
	for _, user := range config.Users {
		users[user.Username] = user.Password
	}

	return users
}

func (config *Config) GetServerProtocol() string {
	return config.Server.Protocol
}
