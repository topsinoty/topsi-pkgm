package core

type Package struct {
	Name    string
	Address string
}

type Verified[Manifest any] struct {
	Name     string
	Manifest Manifest
}

type Storage interface {
	Installed() ([]Package, error)
	Artifact(installed Package) ([]byte, error)
	Retain(installed Package, artifact []byte) error
	Release(installed Package) error
	Allowed() (names []string, err error)
	Allow(name string) error
	Disallow(name string) error
}

type Source interface {
	Read(path string) ([]byte, error)
	Download(address string) ([]byte, error)
}

type Reader[Manifest any] interface {
	Inspect(artifact []byte) (Verified[Manifest], error)
}

type Kernel[Manifest any] interface {
	Stage(read Manifest) error
	Unstage(name string) error
}

type Authority interface {
	Authorize(operation string) error
}
