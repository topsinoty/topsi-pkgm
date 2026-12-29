package core

import (
	"cmp"
	"errors"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

type Packages[Manifest any] struct {
	storage   Storage
	loader    Loader[Manifest]
	authority Authority
}

func New[Manifest any](
	storage Storage,
	loader Loader[Manifest],
	authority Authority,
) *Packages[Manifest] {
	return &Packages[Manifest]{
		storage:   storage,
		loader:    loader,
		authority: authority,
	}
}

func (packages *Packages[Manifest]) Install(artifact []byte) (Verified[Manifest], error) {
	if err := packages.authority.Authorize("Install"); err != nil {
		return Verified[Manifest]{}, err
	}

	verified, err := packages.loader.Inspect(artifact)

	if err != nil {
		return verified, err
	}

	installed, err := packages.storage.Installed()

	if err != nil {
		return verified, err
	}

	replaced := slices.DeleteFunc(installed, func(found Package) bool {
		return found.Name != verified.Name || found == verified.Package
	})

	for _, older := range replaced {
		if err := packages.unstage(older.Module); err != nil {
			return verified, err
		}
	}

	if err := packages.storage.Retain(verified.Package, artifact); err != nil {
		return verified, errors.Join(err, packages.readyAgain(replaced))
	}

	for _, older := range replaced {
		if err := packages.release(older); err != nil {
			return verified, err
		}
	}

	return verified, nil
}

func (packages *Packages[Manifest]) ListInstalled() ([]Package, error) {
	if err := packages.authority.Authorize("ListInstalled"); err != nil {
		return nil, err
	}

	installed, err := packages.storage.Installed()

	slices.SortFunc(installed, func(left, right Package) int { return cmp.Compare(left.Module, right.Module) })

	return installed, err
}

func (packages *Packages[Manifest]) Describe(module string) (Manifest, error) {
	var none Manifest

	if err := packages.authority.Authorize("Describe"); err != nil {
		return none, err
	}

	artifact, err := packages.artifact(module)

	if err != nil {
		return none, err
	}

	verified, err := packages.loader.Inspect(artifact)

	if err != nil {
		return none, err
	}

	if verified.Module != module {
		return none, values.Invalid
	}

	return verified.Manifest, nil
}

func (packages *Packages[Manifest]) Start(module string) (string, error) {
	if err := packages.authority.Authorize("Start"); err != nil {
		return "", err
	}

	if err := packages.stage(module); err != nil {
		return "", err
	}

	return packages.loader.Activate(module)
}

func (packages *Packages[Manifest]) Remove(module string) error {
	if err := packages.authority.Authorize("Remove"); err != nil {
		return err
	}

	installed, err := packages.record(module)

	if err != nil {
		return err
	}

	if err := packages.unstage(module); err != nil {
		return err
	}

	return packages.release(installed)
}

func (packages *Packages[Manifest]) record(module string) (Package, error) {
	installed, err := packages.storage.Installed()

	if err != nil {
		return Package{}, err
	}

	at := slices.IndexFunc(installed, func(found Package) bool { return found.Module == module })

	if at < 0 {
		return Package{}, values.Missing
	}

	return installed[at], nil
}

func (packages *Packages[Manifest]) artifact(module string) ([]byte, error) {
	installed, err := packages.record(module)

	if err != nil {
		return nil, err
	}

	return packages.storage.Artifact(installed)
}

func (packages *Packages[Manifest]) stage(module string) error {
	artifact, err := packages.artifact(module)

	if err != nil {
		return err
	}

	staged, err := packages.loader.Stage(artifact)

	if err == nil && staged != module {
		return values.Invalid
	}

	return err
}

func (packages *Packages[Manifest]) unstage(module string) error {
	err := packages.loader.Unstage(module)

	if errors.Is(err, values.Missing) {
		return nil
	}

	return err
}

func (packages *Packages[Manifest]) release(installed Package) error {
	if err := packages.storage.Disallow(installed.Module); err != nil {
		return err
	}

	return packages.storage.Release(installed)
}
