package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/loader"
	"github.com/topsinoty/topsi-pkgm/core"
)

type Loader struct{}

func (Loader) Inspect(artifact []byte) (core.Verified[types.Manifest], error) {
	inspected, err := wire.Take(loader.Inspect(cm.ToList(artifact)))

	return core.Verified[types.Manifest]{
		Package:  core.Package{Name: string(inspected.Manifest.Name), Module: string(inspected.Module)},
		Manifest: inspected.Manifest,
	}, err
}

func (Loader) Stage(artifact []byte) (string, error) {
	return wire.ID(loader.Load(cm.ToList(artifact)))
}

func (Loader) Approve(module string) error {
	return wire.Ended(loader.Approve(types.ModuleID(module)))
}

func (Loader) Unstage(module string) error {
	return wire.Ended(loader.Unload(types.ModuleID(module)))
}

func (Loader) Activate(module string) (string, error) {
	return wire.ID(loader.Activate(types.ModuleID(module)))
}
