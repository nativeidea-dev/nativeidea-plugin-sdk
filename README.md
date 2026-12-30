# NativeIDEA Plugin SDK

Official Go Plugin SDK, versioned JSON host-service wire protocol, Ed25519 package signing utilities, and `nsgo_nativeext.h` v1 C-ABI contract for building native plugins for [NativeIDEA](https://github.com/nativeidea-dev/nativeidea).

## Highlights

- **Zero external dependencies**: `pkg/pluginapi` uses only the Go standard library and compiles cleanly with `CGO_ENABLED=0`.
- **Stable C-ABI header**: Ships `include/nsgo_nativeext.h` (also embedded via `pluginapi.CHeader()`) for Go (`-buildmode=c-shared`), C, C++, Rust, Zig, and Swift plugins.
- **Complete v1 / v1.x host service protocol**: Typed Go client wrappers for `actions`, `views`, `themes`, `settings`, `notifications`, `editor`, `workspace`, `projectview`, `vcs`, `tasks`, `languages`, `ui`, `secrets`, `ssh`, and `database`.
- **Ed25519 signing & deterministic packaging**: `SignDirectory`, `VerifyPublisherSignature`, `AddRegistrySignature`, `BuildPackageZIP`, and the `cmd/nativeidea-plugin` CLI.

## Installation

```sh
go get github.com/nativeidea-dev/nativeidea-plugin-sdk@v0.1.0
```

## Quick Start

1. Export the C ABI header into your plugin directory:
   ```sh
   go run github.com/nativeidea-dev/nativeidea-plugin-sdk/cmd/nativeidea-plugin@v0.1.0 header -out nsgo_nativeext.h
   ```
2. Import `github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi` and compile your plugin as a shared library:
   ```sh
   CGO_ENABLED=1 go build -buildmode=c-shared -o lib/libmyplugin.dylib .
   ```
3. Generate an Ed25519 key pair, sign your staged plugin directory, and pack a `.niplugin` archive:
   ```sh
   nativeidea-plugin keygen -out publisher.key
   nativeidea-plugin sign -dir ./stage -id acme.hello -version 1.0.0 -target macos_arm64 -key-id acme-2026 -priv publisher.key
   nativeidea-plugin pack -dir ./stage -out acme.hello-1.0.0-macos_arm64.niplugin
   ```

See [docs/plugin-sdk.md](docs/plugin-sdk.md) for the full dual-manifest specification (`nativeidea-plugin.yaml` + `nativeext.yaml`), resident unload rules, and marketplace publishing flow.

## Related Repositories

- [nativeidea-dev/nativeidea](https://github.com/nativeidea-dev/nativeidea) — NativeIDEA desktop IDE host
- [nativeidea-dev/nativeidea-official-plugins](https://github.com/nativeidea-dev/nativeidea-official-plugins) — Official first-party plugins (including NativeVim)
- [nativeidea-dev/nativeidea-plugins](https://github.com/nativeidea-dev/nativeidea-plugins) — Community Plugin Marketplace Registry

## License

Apache License 2.0 — see [LICENSE](LICENSE).
