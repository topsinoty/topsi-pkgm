package core

type Package struct {
	Name   string
	Module string
}

type Verified[Manifest any] struct {
	Package
	Manifest Manifest
}

type Storage interface {
	Installed() ([]Package, error)
	Artifact(installed Package) ([]byte, error)
	Retain(installed Package, artifact []byte) error
	Release(installed Package) error
	Allowed() (modules []string, err error)
	Allow(module string) error
	Disallow(module string) error
}

type Loader[Manifest any] interface {
	Inspect(artifact []byte) (Verified[Manifest], error)
	Stage(artifact []byte) (module string, err error)
	Approve(module string) error
	Unstage(module string) error
	Activate(module string) (instance string, err error)
}

type Authority interface {
	Authorize(operation string) error
}
