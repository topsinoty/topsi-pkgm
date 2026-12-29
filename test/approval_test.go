package core_test

import (
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-pkgm/core"
)

func resumes(t *testing.T, packages *core.Packages[string], after, name, refusal string) {
	t.Helper()

	found, refused, err := packages.Resume(after)
	test.Expect(t, err, "ok")
	test.Expect(t, refused, refusal)

	if found != name {
		t.Fatalf("got %s, want %s", found, name)
	}
}

func Test_s14_only_an_allowed_module_is_staged_and_approved_after_a_reload(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	install(t, packages, "other bytes", "other")
	resumes(t, packages, "", "", "ok")

	if len(system.staged) > 0 || len(system.approved) > 0 {
		t.Fatal(system.staged, system.approved)
	}

	test.Expect(t, packages.Allow("other"), "ok")
	clear(system.staged)
	clear(system.approved)
	resumes(t, packages, "", "other", "ok")
	resumes(t, packages, "other", "", "ok")

	if !system.staged["other"] || !system.approved["other"] || system.staged["app"] {
		t.Fatal(system.staged, system.approved)
	}
}

func Test_s14_v02_a_damaged_module_is_named_with_its_reason_and_the_next_one_is_made_ready(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	install(t, packages, "other bytes", "other")
	test.Expect(t, packages.Allow("app"), "ok")
	test.Expect(t, packages.Allow("other"), "ok")
	clear(system.approved)
	system.installed["app"] = []byte("damaged")
	resumes(t, packages, "", "app", "INVALID")
	resumes(t, packages, "app", "other", "ok")

	if system.approved["app"] {
		t.Fatal(system.approved)
	}
}

func Test_s02_s14_a_newer_module_takes_the_place_of_the_older_and_must_be_allowed_again(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	test.Expect(t, packages.Allow("app"), "ok")
	install(t, packages, "newer bytes", "newer")
	lists(t, packages, "newer")
	resumes(t, packages, "", "", "ok")

	if len(system.allowed) > 0 || system.staged["app"] {
		t.Fatal(system.allowed, system.staged)
	}
}

func Test_s02_a_running_module_is_not_replaced(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	system.active["app"] = true

	_, err := packages.Install([]byte("newer bytes"))
	test.Expect(t, err, "BUSY")
	lists(t, packages, "app")
}

func Test_s14_a_name_the_system_has_is_refused_and_not_remembered(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	system.refused["Stage"] = values.Conflict
	test.Expect(t, packages.Allow("app"), "CONFLICT")

	if len(system.allowed) > 0 || len(system.approved) > 0 {
		t.Fatal(system.allowed, system.approved)
	}
}

func Test_s02_v02_an_upgrade_that_storage_refuses_leaves_the_allowed_module_ready(t *testing.T) {
	packages, system := opened()
	install(t, packages, "app bytes", "app")
	test.Expect(t, packages.Allow("app"), "ok")
	system.refused["Retain"] = values.Exhausted

	_, err := packages.Install([]byte("newer bytes"))
	test.Expect(t, err, "EXHAUSTED")

	if !system.staged["app"] || !system.allowed["app"] {
		t.Fatal(system.staged, system.allowed)
	}
}
