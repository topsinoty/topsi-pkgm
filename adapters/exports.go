package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	provided "github.com/topsinoty/topsi-pkgm/bindings/packages"
	"github.com/topsinoty/topsi-pkgm/core"
)

type (
	modulesResult  = cm.Result[provided.ModuleIds, provided.ModuleIds, types.Error]
	resumeResult   = cm.Result[provided.ResumeOutputShape, provided.ResumeOutput, types.Error]
	manifestResult = cm.Result[provided.ManifestShape, types.Manifest, types.Error]
)

func ExportPackages(packages *core.Packages[types.Manifest]) {
	provided.Exports.Install = wire.Serve1(func(artifact cm.List[uint8]) wire.Named[types.ModuleID] {
		installed, err := packages.Install(artifact.Slice())

		return wire.Identified[types.ModuleID](installed.Module, err)
	})

	provided.Exports.Allow = wire.Serve1(func(module types.ModuleID) wire.Unit {
		return wire.Done(packages.Allow(string(module)))
	})

	provided.Exports.Resume = wire.Serve1(func(after cm.Option[types.ID]) resumeResult {
		return wire.Answer[resumeResult](resume(packages, after))
	})

	provided.Exports.ListInstalled = wire.Serve0(func() modulesResult {
		modules, err := packages.ListInstalled()

		return wire.Answer[modulesResult](provided.ModuleIds(cm.ToList(wire.Each(modules, moduleID))), err)
	})

	provided.Exports.Describe = wire.Serve1(func(module types.ModuleID) manifestResult {
		return wire.Answer[manifestResult](packages.Describe(string(module)))
	})

	provided.Exports.Start = wire.Serve1(func(module types.ModuleID) wire.Named[types.InstanceID] {
		return wire.Identified[types.InstanceID](packages.Start(string(module)))
	})

	provided.Exports.Remove = wire.Serve1(func(module types.ModuleID) wire.Unit {
		return wire.Done(packages.Remove(string(module)))
	})
}

func moduleID(installed core.Package) types.ModuleID {
	return types.ModuleID(installed.Module)
}

func resume(packages *core.Packages[types.Manifest], after cm.Option[types.ID]) (provided.ResumeOutput, error) {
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
