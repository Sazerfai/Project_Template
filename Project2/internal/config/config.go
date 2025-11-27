package config

import (
	"github.com/kelseyhightower/envconfig"
)

type Conf struct {
	//TODO: Что можно делать с конфигом? Что такое required/default?
	//ServiceName string `envconfig:"SERVICE_NAME" required:"true"`
	ServiceName string `envconfig:"SERVICE_NAME" default:"project-one"`
}

func New() (conf Conf, err error) {
	err = envconfig.Process("", &conf)
	if err != nil {
		return conf, err
	}

	return conf, nil
}
