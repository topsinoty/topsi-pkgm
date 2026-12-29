package core_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-pkgm/core"
)

type system struct {
	installed map[string][]byte
	allowed   map[string]bool
	approved  map[string]bool
	manifests map[string]core.Verified[string]
	active    map[string]bool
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
	var found []core.Package

	for module := range system.installed {
		found = append(found, core.Package{Name: system.named(module), Module: module})
	}

	return found, system.take("Installed")
}

func (system *system) named(module string) string {
	for _, verified := range system.manifests {
		if verified.Module == module {
			return verified.Name
		}
	}

	return module
}

func (system *system) Allowed() ([]string, error) {
	return slices.Sorted(maps.Keys(system.allowed)), system.take("Allowed")
}

func (system *system) Allow(module string) error {
	system.allowed[module] = true

	return system.take("Allow")
}

func (system *system) Disallow(module string) error {
	delete(system.allowed, module)

	return system.take("Disallow")
}

func (system *system) Approve(module string) error {
	system.approved[module] = true

	return system.take("Approve")
}

func (system *system) Artifact(installed core.Package) ([]byte, error) {
	if err := system.take("Artifact"); err != nil {
		return nil, err
	}

	artifact, retained := system.installed[installed.Module]

	if !retained {
		return nil, values.Missing
	}

	return artifact, nil
}

func (system *system) Retain(installed core.Package, artifact []byte) error {
	err := system.take("Retain")

	if err == nil || system.lands {
		system.installed[installed.Module] = artifact
	}

	return err
}

func (system *system) Release(installed core.Package) error {
	err := system.take("Release")

	if err == nil || system.lands {
		delete(system.installed, installed.Module)
	}

	return err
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

func (system *system) Stage(artifact []byte) (string, error) {
	verified, valid := system.manifests[string(artifact)]

	if err := system.take("Stage"); err != nil {
		return "", err
	}

	if !valid {
		return "", values.Invalid
	}

	system.staged[verified.Module] = true

	return verified.Module, nil
}

func (system *system) Unstage(module string) error {
	if err := system.take("Unstage"); err != nil {
		return err
	}

	if system.active[module] {
		return values.Busy
	}

	if !system.staged[module] {
		return values.Missing
	}

	delete(system.staged, module)

	return nil
}

func (system *system) Activate(module string) (string, error) {
	if err := system.take("Activate"); err != nil {
		return "", err
	}

	system.active[module] = true

	return "instance of " + module, nil
}

func (system *system) stepsOf(operation func()) []string {
	system.steps = nil

	operation()

	return system.steps
}

func opened() (*core.Packages[string], *system) {
	system := &system{
		installed: map[string][]byte{},
		manifests: map[string]core.Verified[string]{
			"app bytes":   {Package: core.Package{Name: "app", Module: "app"}, Manifest: "app manifest"},
			"newer bytes": {Package: core.Package{Name: "app", Module: "newer"}, Manifest: "newer manifest"},
			"other bytes": {Package: core.Package{Name: "other", Module: "other"}, Manifest: "other manifest"},
		},
		allowed:  map[string]bool{},
		approved: map[string]bool{},
		active:   map[string]bool{},
		staged:   map[string]bool{},
		refused:  map[string]error{},
	}

	return core.New(system, system, system), system
}

func install(t *testing.T, packages *core.Packages[string], artifact, want string) {
	t.Helper()

	installed, err := packages.Install([]byte(artifact))
	test.Expect(t, err, "ok")

	if installed.Module != want {
		t.Fatalf("got %s, want %s", installed.Module, want)
	}
}

func lists(t *testing.T, packages *core.Packages[string], want ...string) {
	t.Helper()

	installed, err := packages.ListInstalled()
	test.Expect(t, err, "ok")

	var modules []string

	for _, found := range installed {
		modules = append(modules, found.Module)
	}

	if !slices.Equal(modules, want) {
		t.Fatalf("got %v, want %v", modules, want)
	}
}
