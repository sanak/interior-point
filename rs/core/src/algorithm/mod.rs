//! Ports of `org.locationtech.jts.algorithm`.

pub(crate) mod centroid;
pub(crate) mod cg_algorithms_dd;
pub(crate) mod interior_point;
pub(crate) mod interior_point_area;
pub(crate) mod interior_point_line;
pub(crate) mod interior_point_point;
pub(crate) mod orientation;

// The point-in-polygon stack, used by `verify_interior_point` and
// `centroid_first_interior_point`.
pub(crate) mod locate;
pub(crate) mod point_location;
pub(crate) mod ray_crossing_counter;
