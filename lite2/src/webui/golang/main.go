package main

import (
	"github.com/ak47less/step1go/lite2"
	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/webaudioapi/malgo"
)

func main() {

	thelib := lite2.GetLib()
	a := thelib.NewApp()
	ws := new(lib.WebServerConfig)
	driver := new(malgo.TheMalgoDriver)

	ws.Enabled = true
	ws.Host = ""
	ws.Port = 9853

	cfg := a.Configure()
	cfg.WebServer = ws
	cfg.Driver = driver

	err := a.Run()
	if err != nil {
		panic(err)
	}

}
