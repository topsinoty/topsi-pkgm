# topsi-pkgm

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the package manager: it installs and keeps packages, and stages the ones the visitor allows so the kernel can start them.

It provides `os.program#Program`, as the `pkgm` command, and calls `os.files#Files`, `os.kernel#Kernel`, `os.network#Network`, `os.storage#Storage`. It serves no service and keeps nothing between runs but what it stores, so a module in any language that provides the same contracts can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says where its contracts come from (`fs`, `host`, `kernel`; `host` is the system), which it calls and serves, what it needs, and its limits.
- `src/` is the Go code. `src/bindings/` is generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.
- `modules/` is what oscli makes, not in Git.

```sh
oscli sync
(cd src && go generate)
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o modules/module.wasm ./src
oscli pack modules/module.wasm
```

`oscli pack` writes `modules/artifact.wasm`. A tag `v<version>` publishes it as a release.

To work against local copies of the contracts, give oscli your own address for a remote of the same name, for example `oscli remote add -g kernel ../topsi-kernel/site`.
