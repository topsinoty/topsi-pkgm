package adapters

import (
	"strings"

	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/files"
	"github.com/topsinoty/topsi-pkgm/bindings/network"
)

func Fetch(source string) ([]byte, error) {
	if strings.Contains(source, "://") {
		return download(source)
	}

	data, err := wire.Take(files.Read(files.Path(source)))

	return data.Slice(), err
}

func download(address string) ([]byte, error) {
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
