package configs

import (
	"bytes"
	_ "embed"
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Environment string

const (
	DevelopmentEnvironment = "develop"
)

//go:embed base.yaml
var baseConfig []byte

type DatabaseSettings struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	Schema   string `mapstructure:"schema"`
}

type EmailSettings struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Pass            string `mapstructure:"password"`
	EnableTLS       bool   `mapstructure:"enable-tls"`
	MailSenderEmail string `mapstructure:"sender-email"`
}

type CORSSettings struct {
	Origins string `mapstructure:"origins"`
	Methods string `mapstructure:"methods"`
	Headers string `mapstructure:"headers"`
}

type HTTPSettings struct {
	Port   string       `mapstructure:"port"`
	Prefix string       `mapstructure:"prefix"`
	IP     string       `mapstructure:"ip"`
	CORS   CORSSettings `mapstructure:"cors"`
}

type AppSettings struct {
	BaseFrontURL    string `mapstructure:"front-url"`
	APIURL          string `mapstructure:"api-url"`
	Name            string `mapstructure:"name"`
	Version         string `mapstructure:"version"`
	InstanceID      string `mapstructure:"instance-id"`
	FrontLoginPath  string `mapstructure:"front-login-path"`
	DefaultPassword string `mapstructure:"default-password"`
}

type ObservabilitySettings struct {
	Endpoint string `mapstructure:"endpoint"`
}

type AuthorizationSettings struct {
	Seed               string `mapstructure:"seed"`
	Issuer             string `mapstructure:"issuer"`
	Audience           string `mapstructure:"audience"`
	AccessTimeInMin    int    `mapstructure:"access-time-in-minutes"`
	RefreshTimeInHours int    `mapstructure:"refresh-time-in-hours"`
}

type Config struct {
	HTTP          HTTPSettings          `mapstructure:"http"`
	App           AppSettings           `mapstructure:"app"`
	Email         EmailSettings         `mapstructure:"email"`
	Database      DatabaseSettings      `mapstructure:"database"`
	Observability ObservabilitySettings `mapstructure:"observability"`
	CasbinModel   string                `mapstructure:"casbin-model"`
	Autorization  AuthorizationSettings `mapstructure:"auth"`
}

func LoadConfig() (*Config, error) {
	var cfg *Config

	viper.SetConfigType("yaml")
	err := viper.ReadConfig(bytes.NewReader(baseConfig))
	if err != nil {
		log.Println("Failed to read config from yaml")
		return nil, err
	}

	viper.SetEnvPrefix("SEAS")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	err = viper.Unmarshal(&cfg)
	return cfg, err
}
