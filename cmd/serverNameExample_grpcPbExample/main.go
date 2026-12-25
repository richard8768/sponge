// Package main is the grpc server of the application.
package main

import (
	"github.com/richard8768/sponge/pkg/app"

	"github.com/richard8768/sponge/cmd/serverNameExample_grpcPbExample/initial"
)

func main() {
	initial.InitApp()
	services := initial.CreateServices()
	closes := initial.Close(services)

	a := app.New(services, closes)
	a.Run()
}
