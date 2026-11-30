package parts

import (
	"github.com/ak47less/step1go/lite2/core"
	"github.com/ak47less/step1go/lite2/lib"
)

func NewModuleHolder() core.ModuleHolder {
	return new(innerModuleHolder)
}

////////////////////////////////////////////////////////////////////////////////

type innerModuleHolder struct {
	info    core.Module
	context *lib.ApplicationContext
}

// GetModule implements [core.ModuleHolder].
func (inst *innerModuleHolder) GetModule() *core.Module {
	dst := new(core.Module)
	*dst = inst.info
	return dst
}

// GetLifeCycle implements [lib.Life].
func (inst *innerModuleHolder) GetLifeCycle() *lib.LifeCycle {
	return &lib.LifeCycle{
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
	}
}

func (inst *innerModuleHolder) innerOnInit(ac *lib.ApplicationContext) error {

	const (
		keyModName = "module.libstep1.name"
		keyModVer  = "module.libstep1.version"
		keyModRev  = "module.libstep1.revision"
	)

	var info core.Module
	gett := ac.Properties.Getter().Required()

	info.Name = gett.GetString(keyModName)
	info.Version = gett.GetString(keyModVer)
	info.Revision = gett.GetInt(keyModRev)

	ac.Module = inst
	inst.context = ac
	inst.info = info

	return gett.Error()
}

func (inst *innerModuleHolder) innerOnCreate() error {

	mod := &inst.info
	logger := inst.context.Logger
	logger.Info("[module name:'%s' version:'%s' rev:%d]", mod.Name, mod.Version, mod.Revision)

	return nil
}

func (inst *innerModuleHolder) _impl() (core.ModuleHolder, lib.Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
