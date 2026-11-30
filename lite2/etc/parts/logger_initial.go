package parts

import (
	"sort"
	"strings"

	"github.com/ak47less/step1go/common"
	"github.com/ak47less/step1go/lite2/lib"
)

////////////////////////////////////////////////////////////////////////////////

func NewLoggerInitializer() lib.Life {
	return new(innerLoggerInitializer)
}

////////////////////////////////////////////////////////////////////////////////

type innerLoggerInitializer struct {
	context   *lib.ApplicationContext
	log_props bool
}

// GetLifeCycle implements [lib.Life].
func (inst *innerLoggerInitializer) GetLifeCycle() *lib.LifeCycle {
	return &lib.LifeCycle{
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
	}
}

func (inst *innerLoggerInitializer) innerOnInit(ac *lib.ApplicationContext) error {

	logger := common.Log()
	pt := ac.Properties.Getter().Required()

	tag := pt.GetString("logger.tag")
	level_str := pt.GetString("logger.level")
	log_props := pt.GetBool("debug.log.props")
	level := inst.innerParseLevel(level_str)

	logger.SetGate(level)
	logger.SetTag(tag)

	ac.Logger = logger
	inst.context = ac
	inst.log_props = log_props

	return pt.Error()
}

func (inst *innerLoggerInitializer) innerOnCreate() error {

	if inst.log_props {
		inst.innerLogProps()
	}

	return nil
}

func (inst *innerLoggerInitializer) innerParseLevel(str string) common.LogLevel {

	str = strings.ToLower(str)

	switch str {
	case "info":
		return common.LogLevelInfo
	case "debug":
		return common.LogLevelDebug
	case "trace":
		return common.LogLevelTrace

	case "warn":
		return common.LogLevelWarn
	case "error":
		return common.LogLevelError
	case "fatal":
		return common.LogLevelFatal
	}

	return common.LogLevelInfo
}

func (inst *innerLoggerInitializer) innerLogProps() {

	pt := inst.context.Properties
	namelist := make([]string, 0)
	logger := inst.context.Logger

	for name := range pt {
		namelist = append(namelist, name)
	}

	sort.Strings(namelist)
	logger.Info("properties:")

	for _, name := range namelist {
		value := pt.GetValue(name)
		logger.Info("  %s = %s", name, value)
	}

	// return nil
}

func (inst *innerLoggerInitializer) _impl() lib.Life {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
