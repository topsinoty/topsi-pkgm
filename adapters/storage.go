package adapters

import (
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/storage"
	"github.com/topsinoty/topsi-pkgm/core"
)

const (
	packagePrefix = "package/"
	allowedPrefix = "allowed/"
)

type Storage struct{}

func (Storage) Installed() ([]core.Package, error) {
	keys, err := list(packagePrefix)

	return wire.Each(keys, packageOf), err
}

func (Storage) Artifact(installed core.Package) ([]byte, error) {
	data, err := wire.Take(storage.Get(keyOf(installed)))

	if err != nil {
		return nil, err
	}

	artifact := data.Some()

	if artifact == nil {
		return nil, values.Missing
	}

	return artifact.Slice(), nil
}

func (Storage) Retain(installed core.Package, artifact []byte) error {
	return wire.Ended(storage.Put(cm.ToList(artifact), keyOf(installed)))
}

func (Storage) Release(installed core.Package) error {
	return wire.Ended(storage.Delete(keyOf(installed)))
}

func (Storage) Allowed() ([]string, error) {
	return list(allowedPrefix)
}

func (Storage) Allow(module string) error {
	return wire.Ended(storage.Put(cm.List[uint8]{}, types.ID(allowedPrefix+module)))
}

func (Storage) Disallow(module string) error {
	return wire.Ended(storage.Delete(types.ID(allowedPrefix + module)))
}

func list(prefix string) ([]string, error) {
	keys, err := wire.Take(storage.List(types.ID(prefix)))

	return wire.Each(keys.Slice(), func(key types.ID) string { return strings.TrimPrefix(string(key), prefix) }), err
}

func keyOf(installed core.Package) types.ID {
	return types.ID(packagePrefix + installed.Name + "/" + installed.Module)
}

func packageOf(key string) core.Package {
	at := strings.LastIndex(key, "/")

	return core.Package{Name: key[:at], Module: key[at+1:]}
}
