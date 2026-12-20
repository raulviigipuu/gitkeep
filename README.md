# gitkeep

A small Go CLI utility that adds `.gitkeep` files to empty directories inside a Git repository and removes stale `.gitkeep` files from non-empty directories, while skipping `.git/` and Git-ignored paths.

## Build & Install

```sh
go build -o gitkeep ./cmd/gitkeep
```

Or install to `GOBIN`:

```sh
go install ./cmd/gitkeep
```

## Usage

```sh
gitkeep [options] [path]
```

Examples:

```sh
gitkeep
gitkeep ./path/to/dir
gitkeep -v
gitkeep -h
```

## Testing

```sh
go test -v ./...
```

## License

MIT License — see [LICENSE](LICENSE) for details.
