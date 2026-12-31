package main

import (
	"fmt"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/program"
	"github.com/topsinoty/topsi-pkgm/core"
)

const usage = `pkgm install <address or file>
pkgm allow <name>
pkgm list
pkgm remove <name>`

type command struct {
	packages *core.Packages[artifact.Artifact]
}

type runOutcome = cm.Result[program.RunOutputShape, program.RunOutput, types.Error]

func (command command) run(arguments program.Arguments) runOutcome {
	text, err := command.perform(arguments.Slice())

	switch {
	case err != nil:
		return ended(wire.Refused, wire.Described(err))
	case text == "":
		return ended(wire.Misused, usage)
	}

	return ended(wire.Success, text)
}

func ended(code int32, text string) runOutcome {
	return cm.OK[runOutcome](program.RunOutput{Code: code, Text: text})
}

func (command command) perform(words []string) (string, error) {
	if len(words) == 1 && words[0] == "list" {
		return command.list()
	}

	if len(words) != 2 {
		return "", nil
	}

	switch words[0] {
	case "install":
		return command.install(words[1])

	case "allow":
		return fmt.Sprintf("%s is ready. Type its name to use it.", words[1]), command.packages.Allow(words[1])

	case "remove":
		return fmt.Sprintf("%s is removed.", words[1]), command.packages.Remove(words[1])
	}

	return "", nil
}

func (command command) install(address string) (string, error) {
	name, err := command.packages.Install(address)

	if err != nil {
		return "", err
	}

	read, err := command.packages.Describe(name)

	if err != nil {
		return "", err
	}

	lines := []string{fmt.Sprintf("%s %s is installed. It asks for:", name, read.Manifest.Version)}

	for _, need := range read.Manifest.Needs {
		lines = append(lines, fmt.Sprintf("  %s %s", need.Target, need.Action))
	}

	if len(lines) == 1 {
		lines = append(lines, "  nothing")
	}

	return strings.Join(append(lines, "To approve that and use it: pkgm allow "+name), "\n"), nil
}

func (command command) list() (string, error) {
	names, err := command.packages.ListInstalled()

	if err != nil {
		return "", err
	}

	if len(names) == 0 {
		return "Nothing is installed.", nil
	}

	return strings.Join(names, "\n"), nil
}
