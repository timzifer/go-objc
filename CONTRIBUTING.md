# Contributing

Issues and pull requests are welcome. For a larger change, open an issue
first so we can agree on the API before you write the code.

## Before you open a pull request

CI runs the same checks. The tests need a Mac; without one only the generator is tested:

```sh
gofmt -l .                     # prints nothing
go mod tidy -diff              # prints nothing
go vet ./...
CGO_ENABLED=1 go test -race -count=1 ./...
GOOS=darwin golangci-lint run  # v2
```

The module must keep building with `CGO_ENABLED=0`, for other systems than
macOS as well (where the library package is empty).

## Conventions

- Everything goes through purego, no cgo.
- No framework is wrapped here. Bindings belong to the module that needs them.
- An error names the class, the selector or the symbol it is about.
