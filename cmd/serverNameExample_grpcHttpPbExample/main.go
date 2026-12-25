// Package main is the http and grpc server of the application.
package main

import (
	"github.com/richard8768/sponge/pkg/app"

	"github.com/richard8768/sponge/cmd/serverNameExample_grpcHttpPbExample/initial"
)

func main() {
	initial.InitApp()
	services := initial.CreateServices()
	closes := initial.Close(services)

	a := app.New(services, closes)
	a.Run()
}
