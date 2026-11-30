package lib

import "github.com/ak47less/step1go/lite2/core"

////////////////////////////////////////////////////////////////////////////////

type ConfiguratorOrder int

const (
	ConfiguratorOrderNone ConfiguratorOrder = iota

	ConfiguratorOrderDefault
	ConfiguratorOrderFinal
	ConfiguratorOrderCli
	ConfiguratorOrderLib
)

////////////////////////////////////////////////////////////////////////////////

type Configuration struct {
	Properties core.Properties

	WebServer *WebServerConfig

	Configurators []*ConfiguratorRegistration

	Parts []any

	ApplicationContextFactory ApplicationContextFactory

	Driver Driver
}

type Configurator interface {
	Configure(cfg *Configuration)
}

type ConfiguratorRegistration struct {
	Name string

	Description string

	Order ConfiguratorOrder

	Configurator Configurator
}

////////////////////////////////////////////////////////////////////////////////

type WebServerConfig struct {
	Enabled bool
	Host    string
	Port    int
}

////////////////////////////////////////////////////////////////////////////////
// EOF
