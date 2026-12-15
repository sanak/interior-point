# interior-point

Compute an interior point (representative point) of a geometry.

Ported from the [JTS Topology Suite](https://github.com/locationtech/jts) `InteriorPoint` algorithm. Geometries are
[`orb`](https://github.com/paulmach/orb) geometries. The package name is `interiorpoint`, because `go` is a keyword.

## Usage

```sh
go get github.com/sanak/interior-point/go
```

```go
import (
	"github.com/paulmach/orb"
	interiorpoint "github.com/sanak/interior-point/go"
)

polygon := orb.Polygon{{{0, 0}, {6, 0}, {6, 2}, {2, 2}, {2, 8}, {0, 8}, {0, 0}}}

point, ok := interiorpoint.InteriorPoint(polygon) // => orb.Point{1, 5}, true
```

An empty geometry returns the zero point and `false`.

## CLI

This module also bundles an `interior-point` command-line program:

```sh
go install github.com/sanak/interior-point/go/cmd/interior-point@latest
```

It reads WKT or GeoJSON, as a literal, a file, or on stdin. See the
[CLI page](https://sanak.github.io/interior-point/cli) for every flag, the output shapes and the exit codes.

## Documentation

Full documentation: [sanak.github.io/interior-point](https://sanak.github.io/interior-point/). The functions and
their four verification outcomes: [Go API reference](https://sanak.github.io/interior-point/api/go).

## License

[MIT](https://github.com/sanak/interior-point/blob/main/LICENSE)

This module contains algorithms ported from JTS (EPL 2.0 / [EDL 1.0](https://github.com/sanak/interior-point/blob/main/LICENSE_EDLv1.txt)).
