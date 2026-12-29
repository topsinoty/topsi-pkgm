# topsi-pkgm

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the package manager: it installs, keeps and starts packages.

It is a WebAssembly component that provides `os.catalog#Catalog@0.5.0`, `os.packages#Packages@0.5.0`, `os.program#Program@0.5.0` and calls `os.files#Files@0.5.0`, `os.loader#Loader@0.5.0`, `os.process#Process@0.5.0`, `os.storage#Storage@0.5.0`, `os.policy#Policy@0.5.0`. Those contracts are all it shares with the system: it knows neither which module provides what it calls nor which language that module is written in, and any component that provides the same contracts can take its place.

The contracts it brings are written in `catalog.smithy`, `packages.smithy`. `wit/` holds the contracts it uses in the form a component is built from, generated from the contracts' Smithy files.

- `mise run check` generates the bindings, then vets, lints and tests.
- `mise run release` also builds the component and collects `dist/module.tar.gz`. A tag `v<version>` publishes that file as a GitHub release.
