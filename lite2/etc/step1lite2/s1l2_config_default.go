package step1lite2

import (
	"github.com/ak47less/step1go/lite2/etc/parts"
	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/ui/restful"
	"github.com/ak47less/step1go/lite2/webaudioapi/mock"
)

func UseDefaultConfig(cfg *lib.Configuration) {

	cr := &lib.ConfiguratorRegistration{
		Name:        "default_config",
		Description: "",
		Order:       lib.ConfiguratorOrderDefault,
	}

	cr.Configurator = new(innerDefaultConfig)
	cfg.Configurators = append(cfg.Configurators, cr)
}

////////////////////////////////////////////////////////////////////////////////

type innerDefaultConfig struct {
}

// Configure implements [lib.Configurator].
func (i *innerDefaultConfig) Configure(cfg *lib.Configuration) {

	// driver

	driver := cfg.Driver
	if driver == nil {
		driver = mock.NewMockDriver()
		cfg.Driver = driver
	}

	// props

	cfg.Properties.SetValue("config.default.done", "yes")

	cfg.Properties.SetValue("cube.banks.capacity", "8")
	cfg.Properties.SetValue("cube.banks.length", "4")
	cfg.Properties.SetValue("cube.steps.capacity", "32")
	cfg.Properties.SetValue("cube.steps.length", "16")
	cfg.Properties.SetValue("cube.tracks.capacity", "12")
	cfg.Properties.SetValue("cube.tracks.length", "6")

	cfg.Properties.SetValue("debug.enabled", "1")
	cfg.Properties.SetValue("debug.log.props", "1")

	cfg.Properties.SetValue("instrument.default.name", "the8bits")
	cfg.Properties.SetValue("instrument.default.preset", "triangle")
	cfg.Properties.SetValue("instrument.default.label", "the8bits_triangle")

	cfg.Properties.SetValue("logger.level", "info")
	cfg.Properties.SetValue("logger.tag", "lite2")

	cfg.Properties.SetValue("server.web.host", "localhost")
	cfg.Properties.SetValue("server.web.port", "9853")
	cfg.Properties.SetValue("server.web.enabled", "1")

	cfg.Properties.SetValue("stopper.wait-loop.enabled", "0")

	// parts

	cfg.Parts = append(cfg.Parts, new(lib.DefaultAppRunner))
	cfg.Parts = append(cfg.Parts, new(lib.DefaultEngine))
	cfg.Parts = append(cfg.Parts, new(lib.DefaultEventDispatcher))
	cfg.Parts = append(cfg.Parts, new(lib.DefaultSequencer))
	cfg.Parts = append(cfg.Parts, new(lib.DefaultSession))
	cfg.Parts = append(cfg.Parts, lib.NewMixer())
	cfg.Parts = append(cfg.Parts, lib.NewClock())
	cfg.Parts = append(cfg.Parts, lib.NewTransport())
	cfg.Parts = append(cfg.Parts, lib.NewInstrumentRegistry())
	cfg.Parts = append(cfg.Parts, lib.NewMVC())
	cfg.Parts = append(cfg.Parts, lib.NewSequencerTrigger())
	cfg.Parts = append(cfg.Parts, lib.NewStopper())
	cfg.Parts = append(cfg.Parts, lib.NewSectionManager())

	cfg.Parts = append(cfg.Parts, new(restful.ServerLoader))

	cfg.Parts = append(cfg.Parts, parts.CreateVirtualInstrument())
	cfg.Parts = append(cfg.Parts, parts.NewModuleHolder())
	cfg.Parts = append(cfg.Parts, parts.NewLoggerInitializer())
	cfg.Parts = append(cfg.Parts, new(parts.CubeInitializer))
	cfg.Parts = append(cfg.Parts, new(parts.The8BitsInstrumentProvider))

}

////////////////////////////////////////////////////////////////////////////////
