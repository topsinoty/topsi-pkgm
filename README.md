# topsi-pkgm

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the package manager: it installs and keeps packages, and stages the ones the visitor allows so the kernel can start them.

It provides `os.program#Program`, as the `pkgm` command, and calls `os.files#Files`, `os.kernel#Kernel`, `os.network#Network`, `os.storage#Storage`. It serves no service and keeps nothing between runs but what it stores, so a module in any language that provides the same contracts can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says where its contracts come from (`fs`, `host`, `kernel`; `host` is the system), which it calls and serves, what it needs, and its limits.
- `src/` is the Go code.
- `modules/` is what is generated, not in Git: what oscli makes, and `modules/bindings/`, the Go that `go generate` makes from the contracts.

```sh
oscli sync
(cd src && go generate)
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o modules/module.wasm ./src
oscli pack modules/module.wasm
```

`oscli pack` writes `modules/artifact.wasm`. A tag `v<version>` has `oscli publish site` add its release, and the contracts it owns, to its Pages, which keep every version; a system names it as `<remote>/<name>@<version>`.

To work against local copies of the contracts, give oscli your own address for a remote of the same name, for example `oscli remote add -g kernel ../topsi-kernel/site`.
