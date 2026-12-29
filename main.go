package main

import (
	_ "embed"

	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/adapters"
	"github.com/topsinoty/topsi-pkgm/bindings/catalog"
	"github.com/topsinoty/topsi-pkgm/bindings/loader"
	"github.com/topsinoty/topsi-pkgm/bindings/program"
	"github.com/topsinoty/topsi-pkgm/core"
)

//go:embed rules.toml
var rules []byte

func init() {
	adapters.ExportPackages(core.New(adapters.Storage{}, adapters.Loader{}, adapters.NewAuthority(rules)))

	catalog.Exports.List = wire.Serve0(listReleases)
	catalog.Exports.Get = wire.Serve1(loader.GetRelease)

	program.Exports.Run = wire.Serve2(command{packages: core.New(adapters.Storage{}, adapters.Loader{}, adapters.Visitor{})}.run)
}

func main() {}
