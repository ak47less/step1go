package core

import "fmt"

////////////////////////////////////////////////////////////////////////////////

// Module aka. ModuleInfo
type Module struct {
	Name     string
	Version  string
	Revision int
}

func (inst *Module) String() string {
	if inst == nil {
		return ""
	}
	const f = "[lite2.module name:'%s' version:'%s' rev:%d ]"
	return fmt.Sprintf(f, inst.Name, inst.Version, inst.Revision)
}

////////////////////////////////////////////////////////////////////////////////

type ModuleHolder interface {
	GetModule() *Module
}

////////////////////////////////////////////////////////////////////////////////
