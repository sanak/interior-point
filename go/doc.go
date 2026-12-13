// Package interiorpoint computes a point guaranteed to lie inside a geometry, a port of JTS's
// InteriorPoint algorithm: a scanline through the polygon for areas, and the vertex nearest the
// centroid for lines and points. Import it as "github.com/sanak/interior-point/go"; the package
// name is interiorpoint because go is a keyword and cannot name a package.
package interiorpoint
