package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Conf struct {
	ServiceName     string        `envconfig:"SERVICE_NAME" default:"project-one"`
	ProcessDuration time.Duration `envconfig:"PROCESS_DURATION" default:"1s"`
}

func New() (conf Conf, err error) {
	err = envconfig.Process("", &conf)
	if err != nil {
		return conf, err
	}

	return conf, nil
}
