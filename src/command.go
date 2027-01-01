package main

import (
	"errors"
	"fmt"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/modules/bindings/program"
	"github.com/topsinoty/topsi-pkgm/src/core"
)

const usage = `pkgm install [--allow] <address or file>
pkgm allow <name>
pkgm resume
pkgm list
pkgm remove <name>`

type unready string

func (found unready) Error() string {
	return string(found)
}

type command struct {
	packages *core.Packages[artifact.Artifact]
}

type runOutcome = cm.Result[program.RunOutputShape, program.RunOutput, types.Error]

func (command command) run(arguments program.Arguments) runOutcome {
	text, err := command.perform(arguments.Slice())

	if found, isUnready := errors.AsType[unready](err); isUnready {
		return ended(wire.Refused, string(found))
	}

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
	switch strings.Join(words, " ") {
	case "list":
		return command.list()

	case "resume":
		return command.resume()
	}

	if len(words) == 3 && words[0] == "install" && words[1] == "--allow" {
		return command.installAllowed(words[2])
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

func (command command) installAllowed(address string) (string, error) {
	name, err := command.packages.Install(address)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s is installed and ready.", name), command.packages.Allow(name)
}

func (command command) resume() (string, error) {
	waiting, err := command.packages.Resume()

	if err != nil || len(waiting) == 0 {
		return "Every allowed module is ready.", err
	}

	lines := make([]string, 0, len(waiting))

	for _, found := range waiting {
		lines = append(lines, fmt.Sprintf("%s is not ready: %s", found.Name, wire.Described(found.Reason)))
	}

	return "", unready(strings.Join(lines, "\n"))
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
