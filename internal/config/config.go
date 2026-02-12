package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
	"smart-pc-mqtt-auth/internal/lib/validator/validations"
)

type Config struct {
	Env        string     `yaml:"env"         validate:"required,oneof=dev local production" env-default:"local"`
	ACL        []ACLRule  `yaml:"acl"         validate:"dive"`
	HTTPServer HTTPServer `yaml:"http_server"`
}

type HTTPServer struct {
	Address     string        `yaml:"address"      env-default:"localhost:8080"`
	Timeout     time.Duration `yaml:"timeout"      env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

type ACLRule struct {
	Permission string `yaml:"permission"            json:"permission"            validate:"required,oneof=allow deny"`
	Action     string `yaml:"action"                json:"action"                validate:"required,oneof=publish subscribe all"`
	Topic      string `yaml:"topic"                 json:"topic"                 validate:"required"`
	QoS        []int  `yaml:"qos,omitempty"         json:"qos,omitempty"         validate:"omitempty,dive,oneof=0 1 2"`
	Retain     *bool  `yaml:"retain,omitempty"      json:"retain,omitempty"      validate:"omitempty"`
	ClientIDRE string `yaml:"clientid_re,omitempty" json:"clientid_re,omitempty" validate:"omitempty,valid_regexp"`
	UsernameRE string `yaml:"username_re,omitempty" json:"username_re,omitempty" validate:"omitempty,valid_regexp"`
	IPAddr     string `yaml:"ipaddr,omitempty"      json:"ipaddr,omitempty"      validate:"omitempty,ip_or_cidr"`
	Zone       string `yaml:"zone,omitempty"        json:"zone,omitempty"        validate:"omitempty"`
	ZoneRE     string `yaml:"zone_re,omitempty"     json:"zone_re,omitempty"     validate:"omitempty,valid_regexp"`
	Listener   string `yaml:"listener,omitempty"    json:"listener,omitempty"    validate:"omitempty"`
	ListenerRE string `yaml:"listener_re,omitempty" json:"listener_re,omitempty" validate:"omitempty,valid_regexp"`

	RequiredScopes []string `yaml:"required_scopes,omitempty" json:"required_scopes,omitempty" validate:"omitempty"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fullConfigPath, _ := filepath.Abs(configPath)
		log.Fatalf("config file does not exists by path \"%s\"", fullConfigPath)
	}

	cfg := &Config{}
	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf("can not read config: %s", err)
	}

	validate := validator.New()
	err := registerCustomValidators(validate)
	if err != nil {
		log.Fatalf("can not register custom validators: %s", err)
	}

	if err := validate.Struct(cfg); err != nil {
		if validationError, ok := errors.AsType[validator.ValidationErrors](err); ok {
			log.Fatalf("config validation failed: %s", validationErrorMessages(validationError))
		}
		log.Fatalf("config validation error: %s", err)
	}

	return cfg
}

func registerCustomValidators(validate *validator.Validate) error {
	const op = "config.registerCustomValidators"

	err := validations.RegisterValidRegexp(validate)
	if err != nil {
		return fmt.Errorf("%s: failed to register \"valid_regexp\" validation: %w", op, err)
	}

	err = validations.RegisterIpOrCidr(validate)
	if err != nil {
		return fmt.Errorf("%s: failed to register \"ip_or_cidr\" validation: %w", op, err)
	}

	return nil
}

func validationErrorMessages(errs validator.ValidationErrors) string {
	var errMsgs []string

	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q is required", err.StructNamespace()),
			)
		case "oneof":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q must be one of %q", err.StructNamespace(), err.Param()),
			)
		case "valid_regexp":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field  %q contains invalid regexp", err.StructNamespace()),
			)
		case "ip_or_cidr":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field  %q contains invalid IP address", err.StructNamespace()),
			)
		default:
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q is not valid", err.StructNamespace()),
			)
		}
	}

	return strings.Join(errMsgs, ", ")
}
