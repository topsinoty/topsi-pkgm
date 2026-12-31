package core_test

import (
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
)

func Test_s03_v02_a_module_that_is_not_installed_is_missing(t *testing.T) {
	packages, _ := opened()

	_, err := packages.Describe("app")
	test.Expect(t, err, "MISSING")
	test.Expect(t, packages.Allow("app"), "MISSING")
	test.Expect(t, packages.Remove("app"), "MISSING")
}

func Test_v02_every_refusal_of_storage_the_source_or_the_kernel_reaches_the_caller(t *testing.T) {
	for _, asked := range []struct {
		operation string
		steps     []string
	}{
		{"Install", []string{"Installed", "Download", "Inspect", "Retain"}},
		{"Allow", []string{"Installed", "Artifact", "Inspect", "Stage", "Allow"}},
		{"Resume", []string{"Installed", "Allowed"}},
		{"ListInstalled", []string{"Installed"}},
		{"Describe", []string{"Installed", "Artifact", "Inspect"}},
		{"Remove", []string{"Installed", "Unstage", "Disallow", "Release"}},
	} {
		for _, step := range asked.steps {
			packages, system := opened()
			install(t, packages, "app bytes", "app")
			system.staged["app"] = true
			system.refused[step] = values.Exhausted

			var err error

			switch asked.operation {
			case "Install":
				_, err = packages.Install("other bytes")

			case "Allow":
				err = packages.Allow("app")

			case "Resume":
				_, _, err = packages.Resume("")

			case "ListInstalled":
				_, err = packages.ListInstalled()

			case "Describe":
				_, err = packages.Describe("app")

			case "Remove":
				err = packages.Remove("app")
			}

			test.Expect(t, err, "EXHAUSTED")

			delete(system.refused, step)
			lists(t, packages, "app")
		}
	}
}

func Test_s02_v02_after_an_uncertain_install_storage_decides_and_a_retry_completes(t *testing.T) {
	for _, lands := range []bool{false, true} {
		packages, system := opened()
		system.refused["Retain"] = values.Unknown
		system.lands = lands

		_, err := packages.Install("app bytes")
		test.Expect(t, err, "UNKNOWN")

		if lands {
			lists(t, packages, "app")
		} else {
			lists(t, packages)
		}

		delete(system.refused, "Retain")
		install(t, packages, "app bytes", "app")
		lists(t, packages, "app")
	}
}

func Test_s03_v02_after_an_uncertain_remove_storage_decides_and_a_retry_never_brings_it_back(t *testing.T) {
	for lands, retried := range map[bool]string{false: "ok", true: "MISSING"} {
		packages, system := opened()
		install(t, packages, "app bytes", "app")
		system.refused["Release"] = values.Unknown
		system.lands = lands

		test.Expect(t, packages.Remove("app"), "UNKNOWN")

		delete(system.refused, "Release")
		test.Expect(t, packages.Remove("app"), retried)
		lists(t, packages)
	}
}
