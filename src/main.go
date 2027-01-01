//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/modules/bindings/program"
	"github.com/topsinoty/topsi-pkgm/src/adapters"
	"github.com/topsinoty/topsi-pkgm/src/core"
)

func init() {
	packages := core.New[artifact.Artifact](adapters.Storage{}, adapters.Source{}, adapters.Reader{}, adapters.Kernel{})
	program.Exports.Run = wire.Serve1(command{packages: packages}.run)
}

func main() {}
