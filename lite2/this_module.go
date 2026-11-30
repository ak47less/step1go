package lite2

const (
	theModuleName     = "github.com/ak47less/step1go/lite2"
	theModuleVersion  = "v0.0.1-20261130-r2"
	theModuleRevision = 2
)

func GetModule() *Module {
	i := &Module{
		Name:     theModuleName,
		Version:  theModuleVersion,
		Revision: theModuleRevision,
	}
	return i
}
