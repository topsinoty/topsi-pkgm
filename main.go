package main

import (
	_ "embed"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/adapters"
	"github.com/topsinoty/topsi-pkgm/bindings/program"
	"github.com/topsinoty/topsi-pkgm/core"
)

//go:embed rules.toml
var rules []byte

func init() {
	adapters.ExportPackages(packages(adapters.NewAuthority(rules)))

	program.Exports.Run = wire.Serve1(command{packages: packages(adapters.Visitor{})}.run)
}

func packages(authority core.Authority) *core.Packages[artifact.Artifact] {
	return core.New(adapters.Storage{}, adapters.Source{}, adapters.Reader{}, adapters.Kernel{}, authority)
}

func main() {}
