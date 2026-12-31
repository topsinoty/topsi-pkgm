package core_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-pkgm/core"
)

type system struct {
	installed map[core.Package][]byte
	allowed   map[string]bool
	manifests map[string]core.Verified[string]
	staged    map[string]bool
	refused   map[string]error
	lands     bool
	steps     []string
}

func (system *system) take(step string) error {
	system.steps = append(system.steps, step)

	return system.refused[step]
}

func (system *system) Authorize(operation string) error {
	return system.take("Authorize " + operation)
}

func (system *system) Installed() ([]core.Package, error) {
	return slices.Collect(maps.Keys(system.installed)), system.take("Installed")
}

func (system *system) Allowed() ([]string, error) {
	return slices.Sorted(maps.Keys(system.allowed)), system.take("Allowed")
}

func (system *system) Allow(name string) error {
	system.allowed[name] = true

	return system.take("Allow")
}

func (system *system) Disallow(name string) error {
	delete(system.allowed, name)

	return system.take("Disallow")
}

func (system *system) Artifact(installed core.Package) ([]byte, error) {
	if err := system.take("Artifact"); err != nil {
		return nil, err
	}

	artifact, retained := system.installed[installed]

	if !retained {
		return nil, values.Missing
	}

	return artifact, nil
}

func (system *system) Retain(installed core.Package, artifact []byte) error {
	err := system.take("Retain")

	if err == nil || system.lands {
		system.installed[installed] = artifact
	}

	return err
}

func (system *system) Release(installed core.Package) error {
	err := system.take("Release")

	if err == nil || system.lands {
		delete(system.installed, installed)
	}

	return err
}

func (system *system) Read(path string) ([]byte, error) {
	return []byte(strings.TrimPrefix(path, "/")), system.take("Read")
}

func (system *system) Download(address string) ([]byte, error) {
	return []byte(address), system.take("Download")
}

func (system *system) Inspect(artifact []byte) (core.Verified[string], error) {
	verified, valid := system.manifests[string(artifact)]

	if err := system.take("Inspect"); err != nil {
		return verified, err
	}

	if !valid {
		return verified, values.Invalid
	}

	return verified, nil
}

func (system *system) Stage(manifest string) error {
	if err := system.take("Stage"); err != nil {
		return err
	}

	for _, verified := range system.manifests {
		if verified.Manifest == manifest {
			system.staged[verified.Name] = true
		}
	}

	return nil
}

func (system *system) Unstage(name string) error {
	if err := system.take("Unstage"); err != nil {
		return err
	}

	if !system.staged[name] {
		return values.Missing
	}

	delete(system.staged, name)

	return nil
}

func (system *system) keep(name string, artifact string) {
	for installed := range system.installed {
		if installed.Name == name {
			system.installed[installed] = []byte(artifact)
		}
	}
}

func (system *system) stepsOf(operation func()) []string {
	system.steps = nil

	operation()

	return system.steps
}

func opened() (*core.Packages[string], *system) {
	system := &system{
		installed: map[core.Package][]byte{},
		manifests: map[string]core.Verified[string]{
			"app bytes":   {Name: "app", Manifest: "app manifest"},
			"newer bytes": {Name: "app", Manifest: "newer manifest"},
			"other bytes": {Name: "other", Manifest: "other manifest"},
			"slash bytes": {Name: "app/other", Manifest: "slash manifest"},
		},
		allowed: map[string]bool{},
		staged:  map[string]bool{},
		refused: map[string]error{},
	}

	return core.New(system, system, system, system, system), system
}

func install(t *testing.T, packages *core.Packages[string], address, want string) {
	t.Helper()

	name, err := packages.Install(address)
	test.Expect(t, err, "ok")

	if name != want {
		t.Fatalf("got %s, want %s", name, want)
	}
}

func lists(t *testing.T, packages *core.Packages[string], want ...string) {
	t.Helper()

	names, err := packages.ListInstalled()
	test.Expect(t, err, "ok")

	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}
