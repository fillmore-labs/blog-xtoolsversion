# `go.vet` files need `golang.org/x/tools` v0.54.0

Example project for the blog post
[“Run your own linters with `go test`: `go.vet` files in Go 1.28”](https://blog.fillmore-labs.com/posts/static-analysis-1/).

It enables a single Staticcheck analyzer in [`go.vet`](go.vet) and shows what happens when your module's
`golang.org/x/tools` is too old.

## Demonstration

`go.mod` selects the Go 1.28 release candidate with a `toolchain` line, so a regular Go installation downloads it when
needed. Run

```sh
GOEXPERIMENT=vetfiles go test
```

and `go.vet` is rejected:

```text
go.vet:1:1: enable honnef.co/go/tools/staticcheck/sa1000.Analyzer: variable has type *analysis.Analyzer, want *go/analysis.Analyzer or []*go/analysis.Analyzer
```

Staticcheck v0.8.2 requires `golang.org/x/tools` v0.51.0, and `GOEXPERIMENT=vetfiles go mod tidy` doesn't select a newer
version than the dependencies ask for.

### Fix

Upgrade `golang.org/x/tools` and run the test again:

```sh
go get golang.org/x/tools@v0.54.0
GOEXPERIMENT=vetfiles go test
```

Now the analyzer runs. The test still fails, but this time because of the bug in [`main.go`](main.go):

```text
./main.go:6:24: error parsing regexp: missing closing ): `(`
go.vet:1:1:     from analyzer "SA1000" (honnef.co/go/tools/staticcheck/sa1000.Analyzer), enabled here
```

## Things to know when you enable an existing analyzer

You need `golang.org/x/tools` v0.54.0 or later. `go.vet` expects the standard library's
[`go/analysis.Analyzer`](https://pkg.go.dev/go/analysis#Analyzer), new in Go 1.28.

Existing analyzers use
[`golang.org/x/tools/go/analysis.Analyzer`](https://pkg.go.dev/golang.org/x/tools/go/analysis#Analyzer), which is an
alias for [`go/analysis.Analyzer`](https://pkg.go.dev/go/analysis#Analyzer) only since v0.54.0. Before that, they are
two different types.

Adding [`vetconfig`](https://github.com/fillmore-labs/vetconfig) with `go get -tool fillmore-labs.com/vetconfig`
upgrades `golang.org/x/tools` automatically.

Either way, the `go` line in your `go.mod` is raised to at least 1.26.0, because `golang.org/x/tools` v0.54.0 requires
it. Go 1.26 is currently the oldest supported release, so this is usually fine. But if your module is a library, its
users need Go 1.26, too. The `go` line also sets the language version and the
[`GODEBUG` defaults](https://go.dev/doc/godebug#default) of your programs.

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE) for details.
