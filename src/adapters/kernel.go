package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/modules/bindings/kernel"
	"github.com/topsinoty/topsi-pkgm/src/core"
)

type Reader struct{}

func (Reader) Inspect(contents []byte) (core.Verified[artifact.Artifact], error) {
	read, err := artifact.Read(contents)

	return core.Verified[artifact.Artifact]{Name: read.Manifest.Name, Manifest: read}, err
}

type Kernel struct{}

func (Kernel) Stage(read artifact.Artifact) error {
	manifest := read.Manifest

	return wire.Ended(kernel.Stage(kernel.Seed{
		Module: types.ID(manifest.Name),
		Image: kernel.Image{
			Profile:  types.ID(manifest.Profile),
			Contents: cm.ToList(read.Image),
			Bundles:  kernel.Bundles(cm.ToList(wire.Each(read.Bundles, cm.ToList[[]uint8]))),
		},
		Limits: wire.ToLimits(manifest.Limits),
		Needs:  wire.ToNeeds(manifest.Needs),
		Serves: wire.Ids(wire.Each(manifest.Exports, func(export values.Contract) string { return export.Service })),
	}))
}

func (Kernel) Unstage(name string) error {
	return wire.Ended(kernel.Unstage(types.ID(name)))
}
