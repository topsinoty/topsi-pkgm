# topsi-pkgm

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the package manager: it installs and keeps packages, and stages the ones the visitor allows so the kernel can start them.

It provides `os.program#Program`, as the `pkgm` command, and calls `os.files#Files`, `os.kernel#Kernel`, `os.network#Network`, `os.storage#Storage`. It serves no service and keeps nothing between runs but what it stores, so a module in any language that provides the same contracts can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says which contracts it calls and serves, what it needs, and its limits.
- `contracts/` holds no contract of its own. oscli fetches the ones it uses.
- `bindings/` is Go generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.

Once, to say where the contracts come from:

```sh
oscli system https://topsinoty.com/assets/system
oscli remote add host https://topsinoty.com/assets/system
oscli remote add fs https://topsinoty.github.io/topsi-fs
oscli remote add kernel https://topsinoty.github.io/topsi-kernel
```

Then:

```sh
oscli sync
go generate
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o module.wasm .
oscli pack module.wasm
```

`oscli pack` writes `artifact.wasm`. A tag `v<version>` publishes it as a release.
