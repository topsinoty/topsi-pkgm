package core

import (
	"errors"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

func (packages *Packages[Manifest]) Allow(name string) error {
	return packages.approve(name)
}

type Unready struct {
	Name   string
	Reason error
}

func (packages *Packages[Manifest]) Resume() ([]Unready, error) {
	allowed, err := packages.storage.Allowed()

	if err != nil {
		return nil, err
	}

	var unready []Unready

	for _, name := range slices.Sorted(slices.Values(allowed)) {
		if err := packages.stage(name); err != nil {
			unready = append(unready, Unready{Name: name, Reason: err})
		}
	}

	return unready, nil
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
