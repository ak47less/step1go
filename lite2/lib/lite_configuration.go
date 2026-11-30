package lib

import "github.com/ak47less/step1go/lite2/core"

////////////////////////////////////////////////////////////////////////////////

type ConfiguratorOrder int

const (
	ConfiguratorOrderNone ConfiguratorOrder = iota

	ConfiguratorOrderDefault
	ConfiguratorOrderLib
	ConfiguratorOrderCli
	ConfiguratorOrderFinal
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

func (inst *Configuration) SetProperty(name, value string) {
	if name == "" || value == "" {
		return
	}
	pt := inst.Properties
	if pt == nil {
		pt = pt.Init()
		inst.Properties = pt
	}
	pt[name] = value
}

func (inst *Configuration) GetProperty(name string) string {
	pt := inst.Properties
	if pt == nil {
		return ""
	}
	return pt[name]
}

////////////////////////////////////////////////////////////////////////////////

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
