# go-objc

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

## Working on it

```sh
CGO_ENABLED=1 go test -race ./...   # needs a Mac; without one only the generator is tested
GOOS=darwin go vet ./...
```

Report security issues privately through
[GitHub](https://github.com/timzifer/go-objc/security/advisories/new).

## License

[MIT](LICENSE)
