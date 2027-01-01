package adapters

import (
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/modules/bindings/files"
	"github.com/topsinoty/topsi-pkgm/modules/bindings/network"
)

type Source struct{}

func (Source) Read(path string) ([]byte, error) {
	data, err := wire.Take(files.Read(files.Path(path)))

	return data.Slice(), err
}

func (Source) Download(address string) ([]byte, error) {
	download, err := wire.ID(network.Open(address))

	if err != nil {
		return nil, err
	}

	var contents []byte

	for {
		next, err := wire.Take(network.Read(network.ID(download)))

		if err != nil {
			return nil, err
		}

		contents = append(contents, next.Data.Slice()...)

		if next.Done {
			return contents, nil
		}
	}
}
