package main

import (
	"github.com/ak47less/step1go/lite2/app"
	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/webaudioapi/malgo"
)

func main() {

	a := new(app.Step1Lite2App)
	ws := new(lib.WebServerConfig)
	driver := new(malgo.TheMalgoDriver)

	ws.Enabled = true
	ws.Host = ""
	ws.Port = 9853

	// ws.Port = 80

	cfg := a.Configure()
	cfg.WebServer = ws
	cfg.Driver = driver

	err := a.Run()
	if err != nil {
		panic(err)
	}

}
