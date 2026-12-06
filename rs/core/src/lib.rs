// The README doubles as the crate docs, so its Rust blocks run as doctests.
#![doc = include_str!("../README.md")]
// JTS Javadoc is copied verbatim (see the comment rule), including its unclosed `<p>` and `<li>`,
// and `@jts` anchors name Java signatures such as `List<Double>`.
#![allow(rustdoc::invalid_html_tags)]

mod algorithm;
mod centroid_first_interior_point;
mod geom;
mod geometry_adapter;
mod math;
mod verify_interior_point;

#[cfg(feature = "cli")]
pub mod cli;

#[cfg(test)]
mod test;

// The blank line below stops rustfmt from sorting `centroid_first_interior_point` first.
pub use algorithm::interior_point::interior_point;
pub use verify_interior_point::{Verification, verify_interior_point};

pub use centroid_first_interior_point::centroid_first_interior_point;
