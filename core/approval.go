package core

import (
	"cmp"
	"errors"
	"slices"
)

func (packages *Packages[Manifest]) Allow(module string) error {
	if err := packages.authority.Authorize("Allow"); err != nil {
		return err
	}

	if err := packages.stage(module); err != nil {
		return err
	}

	if err := packages.storage.Allow(module); err != nil {
		return err
	}

	return packages.loader.Approve(module)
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

	waiting := slices.DeleteFunc(installed, func(found Package) bool {
		return found.Name <= after || !slices.Contains(allowed, found.Module)
	})

	if len(waiting) == 0 {
		return "", nil, nil
	}

	next := slices.MinFunc(waiting, func(left, right Package) int { return cmp.Compare(left.Name, right.Name) })

	return next.Name, packages.ready(next.Module), nil
}

func (packages *Packages[Manifest]) readyAgain(withdrawn []Package) error {
	allowed, err := packages.storage.Allowed()

	for _, older := range withdrawn {
		if slices.Contains(allowed, older.Module) {
			err = errors.Join(err, packages.ready(older.Module))
		}
	}

	return err
}

func (packages *Packages[Manifest]) ready(module string) error {
	if err := packages.stage(module); err != nil {
		return err
	}

	return packages.loader.Approve(module)
}
