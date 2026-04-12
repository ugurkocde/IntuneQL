package main

import "github.com/ugurkocde/IntuneQL/cmd"

// version is set at build time via ldflags:
//
//	go build -ldflags "-X main.version=0.1.0" .
var version string

func main() {
	if version != "" {
		cmd.SetVersion(version)
	}
	cmd.Execute()
}
