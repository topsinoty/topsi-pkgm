package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	provided "github.com/topsinoty/topsi-pkgm/bindings/packages"
	"github.com/topsinoty/topsi-pkgm/core"
)

type (
	namesResult    = cm.Result[provided.Names, provided.Names, types.Error]
	resumeResult   = cm.Result[provided.ResumeOutputShape, provided.ResumeOutput, types.Error]
	manifestResult = cm.Result[provided.ManifestShape, types.Manifest, types.Error]
)

func ExportPackages(packages *core.Packages[artifact.Artifact]) {
	provided.Exports.Install = wire.Serve1(func(address string) wire.Named[types.ID] {
		return wire.Identified[types.ID](packages.Install(address))
	})

	provided.Exports.Allow = wire.Serve1(func(name types.ID) wire.Unit {
		return wire.Done(packages.Allow(string(name)))
	})

	provided.Exports.Resume = wire.Serve1(func(after cm.Option[types.ID]) resumeResult {
		return wire.Answer[resumeResult](resume(packages, after))
	})

	provided.Exports.ListInstalled = wire.Serve0(func() namesResult {
		names, err := packages.ListInstalled()

		return wire.Answer[namesResult](provided.Names(wire.Ids(names)), err)
	})

	provided.Exports.Describe = wire.Serve1(func(name types.ID) manifestResult {
		read, err := packages.Describe(string(name))

		return wire.Answer[manifestResult](wire.ToManifest(read.Manifest), err)
	})

	provided.Exports.Remove = wire.Serve1(func(name types.ID) wire.Unit {
		return wire.Done(packages.Remove(string(name)))
	})
}

func resume(packages *core.Packages[artifact.Artifact], after cm.Option[types.ID]) (provided.ResumeOutput, error) {
	name, refused, err := packages.Resume(string(after.Value()))

	if name == "" || err != nil {
		return provided.ResumeOutput{}, err
	}

	resumed := provided.ResumeOutput{Name: cm.Some(types.ID(name))}

	if refused == nil {
		return resumed, nil
	}

	if reason, modeled := values.Refusal(refused); modeled {
		resumed.Reason = cm.Some(types.Reason(reason))
	} else {
		resumed.Outcome = cm.Some(types.Outcome(values.Interruption(refused)))
	}

	return resumed, nil
}
