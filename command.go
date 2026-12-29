package main

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/files"
	"github.com/topsinoty/topsi-pkgm/bindings/program"
	"github.com/topsinoty/topsi-pkgm/core"
)

type command struct {
	packages *core.Packages[types.Manifest]
}

func (command command) run(arguments program.Arguments, _ program.ID) wire.Code {
	words := arguments.Slice()

	if len(words) != 2 || words[0] != "install" {
		return cm.OK[wire.Code](wire.Misused)
	}

	artifact, err := wire.Take(files.Read(files.Path(words[1])))

	if err != nil {
		return cm.OK[wire.Code](wire.Refused)
	}

	if _, err := command.packages.VerifyAndRetain(artifact.Slice()); err != nil {
		return cm.OK[wire.Code](wire.Refused)
	}

	return cm.OK[wire.Code](wire.Success)
}
