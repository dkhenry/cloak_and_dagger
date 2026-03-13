package main

import (
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/app"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	app.Execute(version, commit, date)
}
