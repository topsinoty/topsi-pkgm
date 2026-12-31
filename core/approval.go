package core

import (
	"errors"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

func (packages *Packages[Manifest]) Allow(name string) error {
	if err := packages.authority.Authorize("Allow"); err != nil {
		return err
	}

	return packages.approve(name)
}

func (packages *Packages[Manifest]) Resume(after string) (name string, refused, err error) {
	installed, err := packages.storage.Installed()

	if err != nil {
		return "", nil, err
	}

	allowed, err := packages.storage.Allowed()

	if err != nil {
		return "", nil, err
	}

	waiting := slices.DeleteFunc(eachName(installed), func(found string) bool {
		return found <= after || !slices.Contains(allowed, found)
	})

	if len(waiting) == 0 {
		return "", nil, nil
	}

	next := slices.Min(waiting)

	return next, packages.stage(next), nil
}

func (packages *Packages[Manifest]) withdraw(name string, replaced []Package) (allowed bool, err error) {
	if len(replaced) == 0 {
		return false, nil
	}

	names, err := packages.storage.Allowed()

	if err != nil {
		return false, err
	}

	if err := packages.unstage(name); err != nil {
		return false, err
	}

	return slices.Contains(names, name), packages.storage.Disallow(name)
}

func (packages *Packages[Manifest]) restore(name string, allowed bool, refused error) error {
	if !allowed || errors.Is(refused, values.Unknown) {
		return nil
	}

	return packages.approve(name)
}

func (packages *Packages[Manifest]) approve(name string) error {
	if err := packages.stage(name); err != nil {
		return err
	}

	return packages.storage.Allow(name)
}

func (packages *Packages[Manifest]) stage(name string) error {
	verified, err := packages.load(name)

	if err != nil {
		return err
	}

	return packages.kernel.Stage(verified.Manifest)
}
