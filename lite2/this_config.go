package lite2

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/lib"
)

type innerLibConfigurator struct {
}

// Configure implements [lib.Configurator].
func (inst *innerLibConfigurator) Configure(cfg *lib.Configuration) {

	const (
		keyModName = "module.libstep1.name"
		keyModVer  = "module.libstep1.version"
		keyModRev  = "module.libstep1.revision"
	)

	pt := cfg.Properties
	if pt == nil {
		pt = pt.Init()
		cfg.Properties = pt
	}

	info := GetModule()
	rev := fmt.Sprint(info.Revision)

	pt.SetValue(keyModName, info.Name)
	pt.SetValue(keyModVer, info.Version)
	pt.SetValue(keyModRev, rev)

}

func (inst *innerLibConfigurator) _impl() lib.Configurator {
	return inst
}
