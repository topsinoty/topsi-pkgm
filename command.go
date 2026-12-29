package main

import (
	"fmt"
	"slices"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/adapters"
	"github.com/topsinoty/topsi-pkgm/bindings/program"
	"github.com/topsinoty/topsi-pkgm/core"
)

const usage = `pkgm install <address or file>
pkgm allow <name>
pkgm list
pkgm remove <name>`

type command struct {
	packages *core.Packages[types.Manifest]
}

type runOutcome = cm.Result[program.RunOutputShape, program.RunOutput, types.Error]

func (command command) run(arguments program.Arguments, _ program.ID) runOutcome {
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
		return command.change(words[1], command.packages.Allow, "%s is ready. Type its name to use it.")

	case "remove":
		return command.change(words[1], command.packages.Remove, "%s is removed.")
	}

	return "", nil
}

func (command command) install(source string) (string, error) {
	artifact, err := adapters.Fetch(source)

	if err != nil {
		return "", err
	}

	installed, err := command.packages.Install(artifact)

	if err != nil {
		return "", err
	}

	lines := []string{fmt.Sprintf("%s %s is installed. It asks for:", installed.Name, installed.Manifest.Version)}

	for _, need := range installed.Manifest.Needs.Slice() {
		lines = append(lines, fmt.Sprintf("  %s %s", need.Target, need.Action))
	}

	if len(lines) == 1 {
		lines = append(lines, "  nothing")
	}

	return strings.Join(append(lines, "To approve that and use it: pkgm allow "+installed.Name), "\n"), nil
}

func (command command) list() (string, error) {
	installed, err := command.packages.ListInstalled()

	if err != nil {
		return "", err
	}

	if len(installed) == 0 {
		return "Nothing is installed.", nil
	}

	names := wire.Each(installed, func(found core.Package) string { return found.Name })
	slices.Sort(names)

	return strings.Join(names, "\n"), nil
}

func (command command) change(name string, act func(module string) error, done string) (string, error) {
	installed, err := command.packages.ListInstalled()

	if err != nil {
		return "", err
	}

	at := slices.IndexFunc(installed, func(found core.Package) bool { return found.Name == name })

	if at < 0 {
		return "", values.Missing
	}

	return fmt.Sprintf(done, name), act(installed[at].Module)
}
