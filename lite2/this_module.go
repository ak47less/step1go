package lite2

const (
	theModuleName     = "github.com/ak47less/step1go/lite2"
	theModuleVersion  = "v0.0.0-20261130"
	theModuleRevision = 1
)

func GetModule() *Module {
	i := &Module{
		Name:     theModuleName,
		Version:  theModuleVersion,
		Revision: theModuleRevision,
	}
	return i
}
