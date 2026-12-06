//! Constants representing the different topological locations
//! which can occur in a {@link Geometry}.
//! The constants are also used as the row and column indices
//! of DE-9IM {@link IntersectionMatrix}es.
//!
//! @jts Location

// NONE and toLocationSymbol are not ported.

/// The location value for the interior of a geometry.
/// Also, DE-9IM row index of the interior of the first geometry and column index of
///  the interior of the second geometry.
///
/// @jts Location#INTERIOR
pub(crate) const INTERIOR: i32 = 0;

/// The location value for the boundary of a geometry.
/// Also, DE-9IM row index of the boundary of the first geometry and column index of
///  the boundary of the second geometry.
///
/// @jts Location#BOUNDARY
pub(crate) const BOUNDARY: i32 = 1;

/// The location value for the exterior of a geometry.
/// Also, DE-9IM row index of the exterior of the first geometry and column index of
///  the exterior of the second geometry.
///
/// @jts Location#EXTERIOR
pub(crate) const EXTERIOR: i32 = 2;
