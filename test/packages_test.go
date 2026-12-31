package core_test

import (
	"slices"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-pkgm/core"
)

func Test_s02_s03_each_operation_takes_its_steps_in_order(t *testing.T) {
	packages, system := opened()
	installs := []string{"Authorize Install", "Installed", "Download", "Inspect", "Retain"}

	for _, asked := range []struct {
		operation func()
		steps     []string
	}{
		{func() { _, _ = packages.Install("app bytes") }, installs},
		{func() { _, _ = packages.Install("other bytes") }, installs},
		{
			func() { _, _ = packages.Install("newer bytes") },
			[]string{"Authorize Install", "Installed", "Download", "Inspect", "Allowed", "Unstage", "Disallow", "Retain", "Release"},
		},
		{func() { _, _ = packages.Install("newer bytes") }, []string{"Authorize Install", "Installed"}},
		{func() { _ = packages.Allow("app") }, []string{"Authorize Allow", "Installed", "Artifact", "Inspect", "Stage", "Allow"}},
		{func() { _, _, _ = packages.Resume("") }, []string{"Installed", "Allowed", "Installed", "Artifact", "Inspect", "Stage"}},
		{func() { _, _ = packages.ListInstalled() }, []string{"Authorize ListInstalled", "Installed"}},
		{func() { _, _ = packages.Describe("app") }, []string{"Authorize Describe", "Installed", "Artifact", "Inspect"}},
		{func() { _ = packages.Remove("other") }, []string{"Authorize Remove", "Installed", "Unstage", "Disallow", "Release"}},
	} {
		if steps := system.stepsOf(asked.operation); !slices.Equal(steps, asked.steps) {
			t.Errorf("got %v, want %v", steps, asked.steps)
		}
	}
}

func Test_s04_a_denied_operation_reaches_neither_storage_nor_the_kernel(t *testing.T) {
	packages, system := opened()

	for operation, call := range map[string]func() error{
		"Install":       func() error { _, err := packages.Install("app bytes"); return err },
		"Allow":         func() error { return packages.Allow("app") },
		"ListInstalled": func() error { _, err := packages.ListInstalled(); return err },
		"Describe":      func() error { _, err := packages.Describe("app"); return err },
		"Remove":        func() error { return packages.Remove("app") },
	} {
		system.refused["Authorize "+operation] = values.Denied

		steps := system.stepsOf(func() { test.Expect(t, call(), "DENIED") })

		if len(steps) != 1 {
			t.Error(operation, steps)
		}
	}
}

func Test_s02_only_a_manifest_with_a_name_without_a_slash_is_retained_and_an_address_is_fetched_once(t *testing.T) {
	packages, system := opened()

	for _, address := range []string{"damaged", "slash bytes"} {
		steps := system.stepsOf(func() {
			_, err := packages.Install(address)
			test.Expect(t, err, "INVALID")
		})

		if slices.Contains(steps, "Retain") {
			t.Fatal(address, steps)
		}
	}

	install(t, packages, "app bytes", "app")

	steps := system.stepsOf(func() { install(t, packages, "app bytes", "app") })

	if slices.Contains(steps, "Download") {
		t.Fatal(steps)
	}

	lists(t, packages, "app")
}

func Test_s02_s03_a_removed_address_is_fetched_again_and_replaces_damaged_bytes(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	system.keep("app", "damaged")

	_, err := packages.Describe("app")
	test.Expect(t, err, "INVALID")
	test.Expect(t, packages.Allow("app"), "INVALID")
	test.Expect(t, packages.Remove("app"), "ok")

	steps := system.stepsOf(func() { install(t, packages, "app bytes", "app") })

	if !slices.Contains(steps, "Download") {
		t.Fatal(steps)
	}

	manifest, err := packages.Describe("app")
	test.Expect(t, err, "ok")

	if manifest != "app manifest" {
		t.Fatal(manifest)
	}
}

func Test_s02_each_operation_starts_from_what_another_process_stored(t *testing.T) {
	packages, system := opened()
	command := core.New(system, system, system, system, system)

	lists(t, packages)
	install(t, command, "other bytes", "other")
	install(t, packages, "app bytes", "app")
	lists(t, command, "app", "other")
	test.Expect(t, packages.Remove("other"), "ok")
	lists(t, command, "app")
}

func Test_s03_remove_unstages_the_module_and_forgets_its_approval(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	test.Expect(t, packages.Allow("app"), "ok")
	test.Expect(t, packages.Remove("app"), "ok")
	lists(t, packages)

	if system.staged["app"] || system.allowed["app"] {
		t.Fatal(system.staged, system.allowed)
	}
}

func Test_s03_v02_bytes_retained_for_another_module_are_neither_described_nor_staged(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	system.keep("app", "other bytes")

	_, err := packages.Describe("app")
	test.Expect(t, err, "INVALID")
	test.Expect(t, packages.Allow("app"), "INVALID")

	if len(system.staged) > 0 {
		t.Fatal(system.staged)
	}
}

func Test_s02_an_address_with_a_leading_slash_is_read_and_any_other_is_downloaded_unchanged(t *testing.T) {
	packages, system := opened()

	for _, asked := range []struct{ address, used, unused string }{
		{"/other bytes", "Read", "Download"},
		{"app bytes", "Download", "Read"},
	} {
		steps := system.stepsOf(func() { _, _ = packages.Install(asked.address) })

		if !slices.Contains(steps, asked.used) || slices.Contains(steps, asked.unused) {
			t.Fatal(asked.address, steps)
		}
	}

	lists(t, packages, "app", "other")
}
