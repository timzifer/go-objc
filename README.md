# go-objc

<p align="center">
  <img src="docs/images/gopher.png" alt="go-objc gopher" width="200">
</p>

[![CI](https://github.com/timzifer/go-objc/actions/workflows/ci.yml/badge.svg)](https://github.com/timzifer/go-objc/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/timzifer/go-objc.svg)](https://pkg.go.dev/github.com/timzifer/go-objc)
[![Release](https://img.shields.io/github/v/release/timzifer/go-objc?sort=semver)](https://github.com/timzifer/go-objc/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/timzifer/go-objc)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**The Objective-C runtime for Go, without cgo.** Package `objc`, a small layer over
[purego](https://github.com/ebitengine/purego).

- **Binding tables that are checked.** List the messages you send; a generator writes typed
  variables, and at start every one of them is verified against the running macOS. A message that
  is not listed does not compile, and one the system does not answer is an error with its name
  instead of a crash.
- **Classes and protocols made in Go,** with a clear error if the name is taken.
- **Helpers** for strings, data, blocks, autorelease pools and associated objects.
- `CGO_ENABLED=0`. On other systems than macOS the package is empty.

It does not wrap any framework.

> **Status: pre-release.** The API may change until v1.

## Binding tables

```
# symbols.txt: <Class> <+|-><selector>
NSStatusBar +systemStatusBar
NSStatusItem -button
```

```go
//go:generate go run github.com/timzifer/go-objc/cmd/objcgen

err := symbols.Resolve("mylib", "/System/Library/Frameworks/AppKit.framework/AppKit")
objc.ID(ClsNSStatusBar).Send(SelSystemStatusBar)
```

`go generate` writes `zsymbols_darwin.go`. Commit it: who uses your package needs no generator.

## Who uses it

[argos](https://github.com/timzifer/argos), [systray](https://github.com/timzifer/systray) and the
macOS services around them. It was a part of `github.com/timzifer/appkit` until v0.12; numbers such
as `appkit#12` in the history belong there.

## Related modules

Small modules for desktop programs in Go. Each can be used on its own, builds without cgo and is under MIT.

| Module | What |
|---|---|
| [systray](https://github.com/timzifer/systray) | A system tray icon with a menu, for macOS and Windows |
| [keryx](https://github.com/timzifer/keryx) | Desktop notifications |
| [argos](https://github.com/timzifer/argos) | Sleep, wake, display, lock and screen saver events on macOS, Windows and Linux |
| [go-macapp](https://github.com/timzifer/go-macapp) | Your program as macOS sees it: `NSApp`, main loop, menus, bundle, start at login |
| [go-mactrust](https://github.com/timzifer/go-mactrust) | Secure Enclave, keychain, socket peers and code signatures on macOS |

## Working on it

```sh
CGO_ENABLED=1 go test -race ./...   # needs a Mac; without one only the generator is tested
GOOS=darwin go vet ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues privately, as described in
[SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
