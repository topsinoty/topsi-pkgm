package core

import (
	"errors"
	"slices"
	"strings"

	"github.com/topsinoty/topsi-lib/go/values"
)

type Packages[Manifest any] struct {
	storage   Storage
	source    Source
	reader    Reader[Manifest]
	kernel    Kernel[Manifest]
	authority Authority
}

func New[Manifest any](
	storage Storage,
	source Source,
	reader Reader[Manifest],
	kernel Kernel[Manifest],
	authority Authority,
) *Packages[Manifest] {
	return &Packages[Manifest]{
		storage:   storage,
		source:    source,
		reader:    reader,
		kernel:    kernel,
		authority: authority,
	}
}

func (packages *Packages[Manifest]) Install(address string) (string, error) {
	if err := packages.authority.Authorize("Install"); err != nil {
		return "", err
	}

	installed, err := packages.storage.Installed()

	if err != nil {
		return "", err
	}

	if name, known := installedFrom(installed, address); known {
		return name, nil
	}

	artifact, err := packages.fetch(address)

	if err != nil {
		return "", err
	}

	verified, err := packages.reader.Inspect(artifact)

	if err != nil {
		return "", err
	}

	if strings.Contains(verified.Name, "/") {
		return "", values.Invalid
	}

	replaced := slices.DeleteFunc(installed, func(found Package) bool {
		return found.Name != verified.Name || found.Address == address
	})

	allowed, err := packages.withdraw(verified.Name, replaced)

	if err != nil {
		return "", err
	}

	if err := packages.storage.Retain(Package{Name: verified.Name, Address: address}, artifact); err != nil {
		return "", errors.Join(err, packages.restore(verified.Name, allowed, err))
	}

	for _, older := range replaced {
		if err := packages.storage.Release(older); err != nil {
			return "", err
		}
	}

	return verified.Name, nil
}

func (packages *Packages[Manifest]) ListInstalled() ([]string, error) {
	if err := packages.authority.Authorize("ListInstalled"); err != nil {
		return nil, err
	}

	installed, err := packages.storage.Installed()

	return slices.Sorted(slices.Values(eachName(installed))), err
}

func (packages *Packages[Manifest]) Describe(name string) (Manifest, error) {
	if err := packages.authority.Authorize("Describe"); err != nil {
		var none Manifest

		return none, err
	}

	verified, err := packages.load(name)

	return verified.Manifest, err
}

func (packages *Packages[Manifest]) Remove(name string) error {
	if err := packages.authority.Authorize("Remove"); err != nil {
		return err
	}

	installed, err := packages.record(name)

	if err != nil {
		return err
	}

	if err := packages.unstage(name); err != nil {
		return err
	}

	if err := packages.storage.Disallow(name); err != nil {
		return err
	}

	return packages.storage.Release(installed)
}

func (packages *Packages[Manifest]) fetch(address string) ([]byte, error) {
	if strings.HasPrefix(address, "/") {
		return packages.source.Read(address)
	}

	return packages.source.Download(address)
}

func installedFrom(installed []Package, address string) (string, bool) {
	at := slices.IndexFunc(installed, func(found Package) bool { return found.Address == address })

	if at < 0 {
		return "", false
	}

	name := installed[at].Name

	return name, !slices.ContainsFunc(installed, func(found Package) bool {
		return found.Name == name && found.Address != address
	})
}

func eachName(installed []Package) []string {
	names := make([]string, 0, len(installed))

	for _, found := range installed {
		names = append(names, found.Name)
	}

	return names
}

func (packages *Packages[Manifest]) record(name string) (Package, error) {
	installed, err := packages.storage.Installed()

	if err != nil {
		return Package{}, err
	}

	at := slices.IndexFunc(installed, func(found Package) bool { return found.Name == name })

	if at < 0 {
		return Package{}, values.Missing
	}

	return installed[at], nil
}

func (packages *Packages[Manifest]) load(name string) (Verified[Manifest], error) {
	installed, err := packages.record(name)

	if err != nil {
		return Verified[Manifest]{}, err
	}

	artifact, err := packages.storage.Artifact(installed)

	if err != nil {
		return Verified[Manifest]{}, err
	}

	verified, err := packages.reader.Inspect(artifact)

	if err == nil && verified.Name != name {
		return Verified[Manifest]{}, values.Invalid
	}

	return verified, err
}

func (packages *Packages[Manifest]) unstage(name string) error {
	err := packages.kernel.Unstage(name)

	if errors.Is(err, values.Missing) {
		return nil
	}

	return err
}
