package main

import (
	"github.com/ak47less/step1go/lite2"
	"github.com/ak47less/step1go/lite2/webaudioapi/malgo"
)

func main() {

	thelib := lite2.GetLib()
	a := thelib.NewApp()
	driver := new(malgo.TheMalgoDriver)

	cfg := a.Configure()
	cfg.Driver = driver

	cfg.SetProperty("server.web.enabled", "1")
	cfg.SetProperty("debug.log.props", "1")
	cfg.SetProperty("stopper.wait-loop.enabled", "1")

	err := a.Run()
	if err != nil {
		panic(err)
	}

}
