package app

import "github.com/ak47less/step1go/lite2/lib"

type Runtime struct {
	context *lib.ApplicationContext
}

func (inst *Runtime) GetApplicationContext() *lib.ApplicationContext {
	return inst.context
}

func (inst *Runtime) Run() error {
	ac := inst.context
	runner := ac.Runner
	return runner.Run(ac)
}
