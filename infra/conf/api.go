package conf

import (
	"strings"

	"github.com/unarto/Xraycorev26.1.3/app/commander"
	loggerservice "github.com/unarto/Xraycorev26.1.3/app/log/command"
	observatoryservice "github.com/unarto/Xraycorev26.1.3/app/observatory/command"
	handlerservice "github.com/unarto/Xraycorev26.1.3/app/proxyman/command"
	routerservice "github.com/unarto/Xraycorev26.1.3/app/router/command"
	statsservice "github.com/unarto/Xraycorev26.1.3/app/stats/command"
	"github.com/unarto/Xraycorev26.1.3/common/errors"
	"github.com/unarto/Xraycorev26.1.3/common/serial"
)

type APIConfig struct {
	Tag      string   `json:"tag"`
	Listen   string   `json:"listen"`
	Services []string `json:"services"`
}

func (c *APIConfig) Build() (*commander.Config, error) {
	if c.Tag == "" {
		return nil, errors.New("API tag can't be empty.")
	}

	services := make([]*serial.TypedMessage, 0, 16)
	for _, s := range c.Services {
		switch strings.ToLower(s) {
		case "reflectionservice":
			services = append(services, serial.ToTypedMessage(&commander.ReflectionConfig{}))
		case "handlerservice":
			services = append(services, serial.ToTypedMessage(&handlerservice.Config{}))
		case "loggerservice":
			services = append(services, serial.ToTypedMessage(&loggerservice.Config{}))
		case "statsservice":
			services = append(services, serial.ToTypedMessage(&statsservice.Config{}))
		case "observatoryservice":
			services = append(services, serial.ToTypedMessage(&observatoryservice.Config{}))
		case "routingservice":
			services = append(services, serial.ToTypedMessage(&routerservice.Config{}))
		}
	}

	return &commander.Config{
		Tag:     c.Tag,
		Listen:  c.Listen,
		Service: services,
	}, nil
}
