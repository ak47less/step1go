package lite2

import "github.com/ak47less/step1go/lite2/lib"

////////////////////////////////////////////////////////////////////////////////

type Lib interface {
	GetModule() *Module

	NewApp() *App
}

func GetLib() Lib {
	return new(innerLib)
}

////////////////////////////////////////////////////////////////////////////////

type innerLib struct {
}

// NewApp implements [Lib].
func (inst *innerLib) NewApp() *App {

	a := new(App)
	cfg := a.Configure()
	cr := &lib.ConfiguratorRegistration{
		Name:         "LibConfigurator",
		Description:  "Configurator of LibLite2",
		Order:        lib.ConfiguratorOrderLib,
		Configurator: new(innerLibConfigurator),
	}

	cfg.Configurators = append(cfg.Configurators, cr)

	return a
}

// GetModuleInfo implements [Lib].
func (inst *innerLib) GetModule() *Module {
	return GetModule()
}

func (inst *innerLib) _impl() Lib {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
