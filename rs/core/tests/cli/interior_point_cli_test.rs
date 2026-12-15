//! In-process tests for the interior-point CLI: flag parsing, io, and run().
//!
//! @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the
//!   prior art for the surface under test; the cases are original.

use interior_point::cli::args::{CliOptions, OutputFormat, help_text, parse_cli_args};
use interior_point::cli::io::{
    Input, InputKind, Members, OutputRecord, read_input, serialize, write_output,
};
use interior_point::cli::run::run;

fn args(argv: &[&str]) -> Vec<String> {
    argv.iter().map(|a| a.to_string()).collect()
}

/// A scratch path unique to this process, so a test that writes a file cannot
/// collide with a concurrently running one.
fn temp_path(name: &str) -> std::path::PathBuf {
    std::env::temp_dir().join(format!("interior-point-cli-{}-{name}", std::process::id()))
}

mod args_tests {
    use super::*;

    #[test]
    fn defaults_with_no_flags() {
        assert_eq!(
            parse_cli_args(&args(&[])).unwrap(),
            CliOptions {
                input: None,
                format: OutputFormat::Geojson,
                output: None,
                verify: false,
                centroid_first: false,
                time: false,
                quiet: false,
                help: false,
            }
        );
    }

    #[test]
    fn carries_a_wkt_literal_through_short_input() {
        assert_eq!(
            parse_cli_args(&args(&["-i", "POINT (1 2)"]))
                .unwrap()
                .input
                .as_deref(),
            Some("POINT (1 2)")
        );
    }

    /// A flag given twice is its last occurrence, not an error. A wrapper script
    /// that appends its own `-f` to a command line the caller already wrote is
    /// the ordinary way to arrive here, and it is what the TypeScript CLI does.
    #[test]
    fn takes_the_last_occurrence_of_a_repeated_flag() {
        let parsed = parse_cli_args(&args(&[
            "-i",
            "POINT (9 9)",
            "-i",
            "POINT (1 2)",
            "-f",
            "wkt",
            "--format",
            "geojson",
            "-q",
            "-q",
        ]))
        .unwrap();
        assert_eq!(parsed.input.as_deref(), Some("POINT (1 2)"));
        assert_eq!(parsed.format, OutputFormat::Geojson);
        assert!(parsed.quiet);
    }

    #[test]
    fn carries_a_geojson_literal_through_long_input_unaltered() {
        let literal = r#"{"type":"Point","coordinates":[1,2]}"#;
        assert_eq!(
            parse_cli_args(&args(&["--input", literal]))
                .unwrap()
                .input
                .as_deref(),
            Some(literal)
        );
    }

    #[test]
    fn accepts_format_wkt() {
        assert_eq!(
            parse_cli_args(&args(&["-f", "wkt"])).unwrap().format,
            OutputFormat::Wkt
        );
    }

    #[test]
    fn rejects_an_unknown_format() {
        let message = parse_cli_args(&args(&["-f", "xml"]))
            .unwrap_err()
            .to_string();
        assert!(message.contains("xml"), "{message}");
    }

    #[test]
    fn rejects_an_unknown_flag() {
        assert!(parse_cli_args(&args(&["--bogus"])).is_err());
    }

    #[test]
    fn rejects_a_positional_argument() {
        assert!(parse_cli_args(&args(&["POINT (1 2)"])).is_err());
    }

    #[test]
    fn sets_centroid_first_from_either_spelling() {
        assert!(parse_cli_args(&args(&["-c"])).unwrap().centroid_first);
        assert!(
            parse_cli_args(&args(&["--centroid-first"]))
                .unwrap()
                .centroid_first
        );
        assert!(!parse_cli_args(&args(&["-q"])).unwrap().centroid_first);
    }

    /// Last occurrence wins, as it does for every other flag. Without
    /// `overrides_with` clap would reject the repetition outright.
    #[test]
    fn takes_the_last_occurrence_of_a_repeated_centroid_first() {
        assert!(
            parse_cli_args(&args(&["-c", "--centroid-first"]))
                .unwrap()
                .centroid_first
        );
    }

    #[test]
    fn sets_verify_from_either_spelling() {
        assert!(parse_cli_args(&args(&["-v"])).unwrap().verify);
        assert!(parse_cli_args(&args(&["--verify"])).unwrap().verify);
        assert!(!parse_cli_args(&args(&["-q"])).unwrap().verify);
    }

    #[test]
    fn sets_time_from_either_spelling() {
        assert!(parse_cli_args(&args(&["-t"])).unwrap().time);
        assert!(parse_cli_args(&args(&["--time"])).unwrap().time);
        assert!(!parse_cli_args(&args(&["-q"])).unwrap().time);
    }

    #[test]
    fn sets_help_and_quiet_from_short_flags() {
        let options = parse_cli_args(&args(&["-h", "-q"])).unwrap();
        assert!(options.help);
        assert!(options.quiet);
    }

    /// One assertion over the whole list rather than one per adjacent pair: the
    /// order is the surface, and comparing the whole vector also catches a flag
    /// added without being placed.
    #[test]
    fn lists_every_long_flag_in_the_help_text_in_surface_order() {
        let help = help_text();
        let flags: Vec<&str> = help
            .lines()
            .filter_map(|line| line.split_whitespace().find(|word| word.starts_with("--")))
            .collect();
        assert_eq!(
            flags,
            [
                "--input",
                "--format",
                "--output",
                "--verify",
                "--centroid-first",
                "--time",
                "--quiet",
                "--help",
            ]
        );
    }

    /// Pins clap's own column, which the TypeScript CLI does not share. Adding a
    /// flag shorter than `--centroid-first` must not move it.
    #[test]
    fn aligns_each_flag_description_at_claps_column() {
        let help = help_text();
        let lines: Vec<&str> = help.lines().collect();
        let line = |flag: &str| {
            *lines
                .iter()
                .find(|line| line.contains(flag))
                .unwrap_or_else(|| panic!("{flag} missing from help text"))
        };
        assert_eq!(
            line("--centroid-first"),
            "  -c, --centroid-first     Prefer the centroid when it lies inside"
        );
        assert!(
            line("--time").contains("Report elapsed time per phase on stderr"),
            "unexpected --time line: {:?}",
            line("--time")
        );
    }
}

mod io_input_tests {
    use super::*;
    use std::fs;

    fn no_stdin() -> impl FnMut() -> std::io::Result<String> {
        || panic!("stdin must not be read when --input is given")
    }

    fn read(arg: &str) -> Input {
        read_input(Some(arg), &mut no_stdin()).unwrap()
    }

    #[test]
    fn parses_a_wkt_literal_to_kind_geometry_with_one_record() {
        let input = read("POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))");
        assert_eq!(input.kind, InputKind::Geometry);
        assert_eq!(input.records.len(), 1);
        assert!(input.records[0].geometry.is_some());
        assert!(input.records[0].meta.is_none());
    }

    #[test]
    fn parses_a_geojson_geometry_literal_to_kind_geometry() {
        let input = read(r#"{"type":"Point","coordinates":[1,2]}"#);
        assert_eq!(input.kind, InputKind::Geometry);
        assert_eq!(input.records.len(), 1);
        assert!(input.records[0].meta.is_none());
    }

    #[test]
    fn parses_a_feature_keeping_properties_and_id_dropping_bbox() {
        let input = read(
            r#"{"type":"Feature","bbox":[0,0,10,10],"id":"a","properties":{"name":"x"},
                "geometry":{"type":"Point","coordinates":[1,2]}}"#,
        );
        assert_eq!(input.kind, InputKind::Feature);
        let meta = input.records[0].meta.as_ref().unwrap();
        assert!(!meta.contains_key("bbox"));
        assert!(!meta.contains_key("geometry"));
        assert!(!meta.contains_key("type"));
        assert_eq!(meta["id"], "a");
        assert_eq!(meta["properties"]["name"], "x");
        // The two surviving members keep the order they were read in.
        assert_eq!(meta.keys().collect::<Vec<_>>(), ["id", "properties"]);
    }

    #[test]
    fn parses_a_feature_collection_in_order_keeping_a_null_geometry() {
        let input = read(
            r#"{"type":"FeatureCollection","features":[
                {"type":"Feature","id":1,"properties":{"n":1},
                 "geometry":{"type":"Point","coordinates":[1,2]}},
                {"type":"Feature","properties":null,"geometry":null}]}"#,
        );
        assert_eq!(input.kind, InputKind::FeatureCollection);
        assert_eq!(input.records.len(), 2);
        assert!(input.records[0].geometry.is_some());
        assert!(input.records[1].geometry.is_none());
        assert_eq!(input.records[0].meta.as_ref().unwrap()["id"], 1);
        // `"properties": null` is kept as null, not dropped.
        assert!(input.records[1].meta.as_ref().unwrap()["properties"].is_null());
    }

    #[test]
    fn reads_stdin_when_input_is_absent() {
        let mut stdin = || Ok("POINT (1 2)".to_string());
        let input = read_input(None, &mut stdin).unwrap();
        assert_eq!(input.kind, InputKind::Geometry);
        assert_eq!(input.records.len(), 1);
    }

    #[test]
    fn reads_an_existing_file_and_classifies_its_contents_by_the_same_rule() {
        let path = temp_path("input.geojson");
        fs::write(
            &path,
            r#"{"type":"Feature","properties":{},"geometry":{"type":"Point","coordinates":[1,2]}}"#,
        )
        .unwrap();
        let input = read(path.to_str().unwrap());
        let _ = fs::remove_file(&path);
        assert_eq!(input.kind, InputKind::Feature);
    }

    #[test]
    fn accepts_newlines_inside_a_wkt_coordinate_list() {
        let input = read("POLYGON ((0 0,\n 10 0,\n 10 10, 0 10, 0 0))");
        assert_eq!(input.kind, InputKind::Geometry);
        assert!(input.records[0].geometry.is_some());
    }

    #[test]
    fn errors_on_unparseable_wkt() {
        assert!(read_input(Some("NOTAGEOM (1 2)"), &mut no_stdin()).is_err());
    }

    #[test]
    fn errors_on_invalid_json() {
        assert!(read_input(Some("{not json"), &mut no_stdin()).is_err());
    }

    #[test]
    fn errors_on_an_unsupported_type_member() {
        assert!(read_input(Some(r#"{"type":"Bogus"}"#), &mut no_stdin()).is_err());
    }

    #[test]
    fn treats_a_path_that_does_not_exist_as_a_wkt_literal() {
        // Matching the TypeScript CLI: only an existing path is a file, so a
        // typo surfaces as an unparseable geometry rather than a stat error.
        let error = read_input(Some("/nope/missing.geojson"), &mut no_stdin()).unwrap_err();
        assert!(!error.to_string().is_empty());
    }
}

mod io_output_tests {
    use super::*;
    use geo_types::coord;
    use std::fs;

    /// Metadata in the order a Feature carrying `id` before `properties`
    /// would have been read in.
    fn feature_with(id: &str, key: &str, value: i64) -> Members {
        let mut properties = Members::new();
        properties.insert(key.to_string(), value.into());
        let mut meta = Members::new();
        meta.insert("id".to_string(), id.into());
        meta.insert("properties".to_string(), properties.into());
        meta
    }

    #[test]
    fn serialises_a_geometry_kind_point_as_bare_geojson() {
        let records = vec![OutputRecord {
            point: Some(coord! { x: 5.0, y: 5.0 }),
            meta: None,
        }];
        assert_eq!(
            serialize(InputKind::Geometry, records, OutputFormat::Geojson),
            "{\"type\":\"Point\",\"coordinates\":[5,5]}\n"
        );
    }

    /// The three number shapes `JSON.stringify` writes: plain decimal, and the
    /// exponential form it switches to above 1e21 and below 1e-6.
    #[test]
    fn serialises_coordinates_outside_the_plain_decimal_band_in_exponential_form() {
        let records = vec![OutputRecord {
            point: Some(coord! { x: 1e21, y: 1e-7 }),
            meta: None,
        }];
        assert_eq!(
            serialize(InputKind::Geometry, records, OutputFormat::Geojson),
            "{\"type\":\"Point\",\"coordinates\":[1e+21,1e-7]}\n"
        );
    }

    /// Two seventeen-digit strings round-trip to this double and sit equally
    /// close to it. ECMAScript takes the one ending in an even digit, and so
    /// must this; the standard library's own shortest form ends in `3`.
    #[test]
    fn breaks_a_tie_between_equally_short_forms_towards_the_even_digit() {
        let records = vec![OutputRecord {
            point: Some(coord! { x: 1186772172624852.2, y: 0.0 }),
            meta: None,
        }];
        assert_eq!(
            serialize(InputKind::Geometry, records, OutputFormat::Geojson),
            "{\"type\":\"Point\",\"coordinates\":[1186772172624852.2,0]}\n"
        );
    }

    #[test]
    fn serialises_negative_zero_as_zero() {
        let records = vec![OutputRecord {
            point: Some(coord! { x: -0.0, y: 0.0 }),
            meta: None,
        }];
        assert_eq!(
            serialize(InputKind::Geometry, records, OutputFormat::Geojson),
            "{\"type\":\"Point\",\"coordinates\":[0,0]}\n"
        );
    }

    /// A number carried through from the input is rendered the same way, so a
    /// property that arrived as `1.0` leaves as `1`, as it would from
    /// `JSON.parse` and back out through `JSON.stringify`.
    #[test]
    fn serialises_a_whole_pass_through_property_without_a_decimal_point() {
        let mut properties = Members::new();
        properties.insert("n".to_string(), 1.0.into());
        let mut meta = Members::new();
        meta.insert("properties".to_string(), properties.into());
        let records = vec![OutputRecord {
            point: Some(coord! { x: 5.0, y: 5.0 }),
            meta: Some(meta),
        }];
        assert_eq!(
            serialize(InputKind::Feature, records, OutputFormat::Geojson),
            "{\"type\":\"Feature\",\"properties\":{\"n\":1},\
             \"geometry\":{\"type\":\"Point\",\"coordinates\":[5,5]}}\n"
        );
    }

    #[test]
    fn serialises_a_geometry_kind_empty_result_as_json_null() {
        let records = vec![OutputRecord {
            point: None,
            meta: None,
        }];
        assert_eq!(
            serialize(InputKind::Geometry, records, OutputFormat::Geojson),
            "null\n"
        );
    }

    #[test]
    fn serialises_wkt_one_line_per_record_point_empty_for_an_empty_result() {
        let records = vec![
            OutputRecord {
                point: Some(coord! { x: 5.0, y: 5.0 }),
                meta: None,
            },
            OutputRecord {
                point: None,
                meta: None,
            },
        ];
        assert_eq!(
            serialize(InputKind::FeatureCollection, records, OutputFormat::Wkt),
            "POINT (5 5)\nPOINT EMPTY\n"
        );
    }

    #[test]
    fn rebuilds_a_feature_around_the_point_with_meta_intact() {
        let records = vec![OutputRecord {
            point: Some(coord! { x: 5.0, y: 5.0 }),
            meta: Some(feature_with("a", "n", 1)),
        }];
        assert_eq!(
            serialize(InputKind::Feature, records, OutputFormat::Geojson),
            "{\"type\":\"Feature\",\"id\":\"a\",\"properties\":{\"n\":1},\
             \"geometry\":{\"type\":\"Point\",\"coordinates\":[5,5]}}\n"
        );
    }

    #[test]
    fn rebuilds_a_feature_collection_in_record_order_null_geometries_kept() {
        let records = vec![
            OutputRecord {
                point: Some(coord! { x: 5.0, y: 5.0 }),
                meta: Some(feature_with("a", "n", 1)),
            },
            OutputRecord {
                point: None,
                meta: Some(feature_with("b", "n", 2)),
            },
        ];
        let text = serialize(InputKind::FeatureCollection, records, OutputFormat::Geojson);
        assert!(
            text.starts_with("{\"type\":\"FeatureCollection\",\"features\":["),
            "{text}"
        );
        assert!(text.contains("\"id\":\"a\""), "{text}");
        assert!(text.contains("\"geometry\":null"), "{text}");
        assert!(text.ends_with("}\n"), "{text}");
        assert!(
            text.find("\"id\":\"a\"").unwrap() < text.find("\"id\":\"b\"").unwrap(),
            "{text}"
        );
    }

    #[test]
    fn serialises_zero_records_in_wkt_mode_as_zero_lines() {
        assert_eq!(
            serialize(InputKind::FeatureCollection, vec![], OutputFormat::Wkt),
            ""
        );
    }

    #[test]
    fn serialises_zero_records_in_geojson_mode_as_an_empty_collection() {
        assert_eq!(
            serialize(InputKind::FeatureCollection, vec![], OutputFormat::Geojson),
            "{\"type\":\"FeatureCollection\",\"features\":[]}\n"
        );
    }

    #[test]
    fn write_output_writes_the_file_instead_of_the_sink_when_a_path_is_given() {
        let path = temp_path("output.txt");
        let mut sink: Vec<u8> = Vec::new();
        write_output("POINT (5 5)\n", Some(path.to_str().unwrap()), &mut sink).unwrap();
        let written = fs::read_to_string(&path).unwrap();
        let _ = fs::remove_file(&path);
        assert_eq!(written, "POINT (5 5)\n");
        assert!(sink.is_empty());
    }

    #[test]
    fn write_output_uses_the_sink_when_no_path_is_given() {
        let mut sink: Vec<u8> = Vec::new();
        write_output("POINT (5 5)\n", None, &mut sink).unwrap();
        assert_eq!(String::from_utf8(sink).unwrap(), "POINT (5 5)\n");
    }
}

mod run_tests {
    use super::*;
    use std::fs;

    /// Drives `run` against in-memory sinks and returns (exit code, stdout, stderr).
    fn drive(argv: &[&str], stdin: &str) -> (i32, String, String) {
        let (mut out, mut err) = (Vec::new(), Vec::new());
        let mut read_stdin = || Ok(stdin.to_string());
        let code = run(&args(argv), &mut out, &mut err, &mut read_stdin);
        (
            code,
            String::from_utf8(out).unwrap(),
            String::from_utf8(err).unwrap(),
        )
    }

    #[test]
    fn wkt_literal_in_geojson_out_by_default() {
        let (code, out, err) = drive(&["-i", "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))"], "");
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[5,5]}\n");
        assert!(err.is_empty());
    }

    /// A coordinate has to survive the read as well as the write. Both JSON
    /// readers on this path are only exact because they carry `float_roundtrip`;
    /// without it this value comes back one ULP away, as `…456e-51`.
    #[test]
    fn reads_a_coordinate_back_as_the_double_it_was_written_as() {
        let (code, out, _) = drive(
            &[
                "-i",
                r#"{"type":"Point","coordinates":[-7.464683915807455e-51,1.1867721726248522e15]}"#,
            ],
            "",
        );
        assert_eq!(code, 0);
        assert_eq!(
            out,
            "{\"type\":\"Point\",\"coordinates\":[-7.464683915807455e-51,1186772172624852.2]}\n"
        );
    }

    #[test]
    fn geojson_geometry_literal_in_wkt_out() {
        let (code, out, _) = drive(
            &[
                "-i",
                r#"{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}"#,
                "-f",
                "wkt",
            ],
            "",
        );
        assert_eq!(code, 0);
        assert_eq!(out, "POINT (5 5)\n");
    }

    #[test]
    fn feature_in_feature_out_properties_and_id_intact_bbox_gone() {
        let (code, out, _) = drive(
            &[
                "-i",
                r#"{"type":"Feature","bbox":[0,0,10,10],"id":"a","properties":{"name":"x"},
                    "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}}"#,
            ],
            "",
        );
        assert_eq!(code, 0);
        assert!(!out.contains("bbox"), "{out}");
        assert!(out.contains("\"id\":\"a\""), "{out}");
        assert!(out.contains("\"name\":\"x\""), "{out}");
        assert!(out.contains("\"coordinates\":[5,5]"), "{out}");
    }

    #[test]
    fn feature_collection_file_in_feature_collection_out_order_kept_bbox_gone() {
        let path = temp_path("collection.geojson");
        fs::write(
            &path,
            r#"{"type":"FeatureCollection","bbox":[0,0,30,10],"features":[
                {"type":"Feature","id":1,"properties":{"n":1},
                 "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                {"type":"Feature","id":2,"properties":{"n":2},
                 "geometry":{"type":"Polygon","coordinates":[[[20,0],[30,0],[30,10],[20,10],[20,0]]]}}]}"#,
        )
        .unwrap();
        let (code, out, _) = drive(&["-i", path.to_str().unwrap()], "");
        let _ = fs::remove_file(&path);
        assert_eq!(code, 0);
        assert!(!out.contains("bbox"), "{out}");
        assert!(out.contains("\"coordinates\":[5,5]"), "{out}");
        assert!(out.contains("\"coordinates\":[25,5]"), "{out}");
        assert!(
            out.find("[5,5]").unwrap() < out.find("[25,5]").unwrap(),
            "{out}"
        );
    }

    #[test]
    fn feature_collection_in_with_format_wkt_one_line_per_feature_in_order() {
        let (code, out, _) = drive(
            &[
                "-f",
                "wkt",
                "-i",
                r#"{"type":"FeatureCollection","features":[
                    {"type":"Feature","properties":null,
                     "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                    {"type":"Feature","properties":null,
                     "geometry":{"type":"Polygon","coordinates":[]}}]}"#,
            ],
            "",
        );
        assert_eq!(code, 0);
        assert_eq!(out, "POINT (5 5)\nPOINT EMPTY\n");
    }

    #[test]
    fn an_empty_result_stays_inside_the_envelope() {
        let (code, out, _) = drive(
            &[
                "-i",
                r#"{"type":"FeatureCollection","features":[
                    {"type":"Feature","properties":{"n":1},
                     "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                    {"type":"Feature","properties":{"n":2},
                     "geometry":{"type":"Polygon","coordinates":[]}}]}"#,
            ],
            "",
        );
        assert_eq!(code, 0);
        assert!(out.contains("\"geometry\":null"), "{out}");
        assert_eq!(out.matches("\"type\":\"Feature\"").count(), 2, "{out}");
    }

    /// Numbers survive the round trip in `JSON.stringify` form at every depth,
    /// whatever shape they were written in.
    #[test]
    fn property_numbers_come_back_out_the_way_json_stringify_writes_them() {
        let (code, out, _) = drive(
            &[
                "-i",
                r#"{"type":"Feature","properties":{"a":1.0,"b":2.50,"c":1e2,"d":3,"e":-0,
                    "nest":{"x":4.0,"y":[1.0,1e21]}},
                    "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}}"#,
            ],
            "",
        );
        assert_eq!(code, 0);
        assert_eq!(
            out,
            "{\"type\":\"Feature\",\"properties\":{\"a\":1,\"b\":2.5,\"c\":100,\"d\":3,\"e\":0,\
             \"nest\":{\"x\":4,\"y\":[1,1e+21]}},\
             \"geometry\":{\"type\":\"Point\",\"coordinates\":[5,5]}}\n"
        );
    }

    #[test]
    fn reads_stdin_when_input_is_absent() {
        let (code, out, _) = drive(&[], "POINT (1 2)");
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[1,2]}\n");
    }

    #[test]
    fn output_writes_the_file_and_nothing_reaches_stdout() {
        let path = temp_path("run-output.txt");
        let (code, out, _) = drive(
            &[
                "-f",
                "wkt",
                "-o",
                path.to_str().unwrap(),
                "-i",
                "POINT (1 2)",
            ],
            "",
        );
        let written = fs::read_to_string(&path).unwrap();
        let _ = fs::remove_file(&path);
        assert_eq!(code, 0);
        assert!(out.is_empty());
        assert_eq!(written, "POINT (1 2)\n");
    }

    #[test]
    fn quiet_suppresses_the_result_entirely_and_beats_output() {
        let path = temp_path("must-not-exist.txt");
        let _ = fs::remove_file(&path);
        let (code, out, err) = drive(
            &["-q", "-o", path.to_str().unwrap(), "-i", "POINT (1 2)"],
            "",
        );
        assert_eq!(code, 0);
        assert!(out.is_empty());
        assert!(err.is_empty());
        assert!(!path.exists(), "--quiet must beat --output");
    }

    #[test]
    fn help_prints_usage_to_out_and_exits_zero() {
        let (code, out, err) = drive(&["--help"], "");
        assert_eq!(code, 0);
        assert!(out.contains("--input"), "{out}");
        assert!(err.is_empty());
    }

    #[test]
    fn unparseable_geometry_exit_one_stdout_empty_stderr_non_empty() {
        let (code, out, err) = drive(&["-i", "NOTAGEOM (1 2)"], "");
        assert_eq!(code, 1);
        assert!(out.is_empty());
        assert!(!err.is_empty());
    }

    #[test]
    fn short_position_exit_one_naming_its_length() {
        for (input, length) in [
            (r#"{"type":"Point","coordinates":[1]}"#, 1),
            (r#"{"type":"Point","coordinates":[]}"#, 0),
            (r#"{"type":"MultiPoint","coordinates":[[1]]}"#, 1),
            (r#"{"type":"LineString","coordinates":[[0,0],[1]]}"#, 1),
            (
                r#"{"type":"MultiLineString","coordinates":[[[0,0],[]]]}"#,
                0,
            ),
            (
                r#"{"type":"Polygon","coordinates":[[[0,0],[1],[1,1],[0,0]]]}"#,
                1,
            ),
            (
                r#"{"type":"MultiPolygon","coordinates":[[[[0,0],[1],[1,1],[0,0]]]]}"#,
                1,
            ),
            (
                r#"{"type":"GeometryCollection","geometries":[{"type":"MultiPoint","coordinates":[[1]]}]}"#,
                1,
            ),
            (
                r#"{"type":"Feature","properties":null,"geometry":{"type":"LineString","coordinates":[[0,0],[1]]}}"#,
                1,
            ),
        ] {
            let (code, out, err) = drive(&["-i", input], "");
            assert_eq!(code, 1, "{input}");
            assert!(out.is_empty(), "{input}");
            assert_eq!(
                err,
                format!("A position must contain two or more elements, but got `{length}`\n"),
                "{input}"
            );
        }
    }

    // The same inputs, with the same exit codes and stdout, are in the
    // TypeScript CLI's tests. Only the error messages differ: each CLI's parsers
    // word their own.
    #[test]
    fn rejects_invalid_input_as_the_typescript_cli_does() {
        for input in [
            "POINT (a b)",
            "POINT (Infinity 1)",
            "LINESTRING (0 0, NaN 1, 2 2)",
            r#"{"type":"Point","coordinates":["a",1]}"#,
            r#"{"type":"Point","coordinates":[1,2,null]}"#,
            r#"{"type":"Point","coordinates":[1e400,2]}"#,
            r#"{"type":"Point","coordinates":[1]}"#,
            r#"{"type":"Point","coordinates":[]}"#,
            r#"{"type":"Point"}"#,
            r#"{"type":"LineString","coordinates":[[0,0],[1]]}"#,
            r#"{"type":"LineString","coordinates":[[0,0,5],[2,2,"x"]]}"#,
            r#"{"type":"LineString","coordinates":5}"#,
            r#"{"type":"MultiPoint","coordinates":[[1]]}"#,
            r#"{"type":"MultiPoint","coordinates":[[]]}"#,
            r#"{"type":"GeometryCollection"}"#,
            r#"{"type":"GeometryCollection","geometries":[{"type":"Bogus"}]}"#,
            r#"{"type":"Feature","properties":null,"geometry":{"type":"Point","coordinates":[1]}}"#,
        ] {
            let (code, out, err) = drive(&["-i", input], "");
            assert_eq!(code, 1, "{input}");
            assert!(out.is_empty(), "{input}");
            assert!(!err.is_empty(), "{input}");
        }
    }

    // geo-types closes an open ring, and a polygon whose shell is empty is empty.
    #[test]
    fn computes_open_rings_and_empty_shells_as_the_typescript_cli_does() {
        for (input, coordinates) in [
            ("POLYGON ((0 0, 10 0, 10 10, 0 10))", "[5,5]"),
            ("POLYGON ((0 0, 1 1))", "[0,0]"),
            (
                r#"{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10]]]}"#,
                "[5,5]",
            ),
            (
                r#"{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4]],[[1,1],[1,2],[2,2]]]}"#,
                "[2,3]",
            ),
            (
                r#"{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4],[0,0]],[]]}"#,
                "[2,2]",
            ),
            (
                r#"{"type":"MultiPolygon","coordinates":[[[]],[[[0,0],[4,0],[4,4],[0,4],[0,0]]]]}"#,
                "[2,2]",
            ),
            // Both WKT readers take a literal too large for a double as infinity.
            ("POINT (1e400 2)", "null"),
            (r#"{"type":"Polygon","coordinates":[[]]}"#, "null"),
            (
                r#"{"type":"Polygon","coordinates":[[],[[0,0],[4,0],[4,4],[0,4],[0,0]]]}"#,
                "null",
            ),
        ] {
            let (code, out, err) = drive(&["-i", input], "");
            let expected = if coordinates == "null" {
                "null".to_string()
            } else {
                format!(r#"{{"type":"Point","coordinates":{coordinates}}}"#)
            };
            assert_eq!(code, 0, "{input}");
            assert_eq!(out, format!("{expected}\n"), "{input}");
            assert!(err.is_empty(), "{input}");
        }
    }

    #[test]
    fn missing_file_exit_one_stdout_empty_stderr_non_empty() {
        let (code, out, err) = drive(&["-i", "/nope/missing.geojson"], "");
        assert_eq!(code, 1);
        assert!(out.is_empty());
        assert!(!err.is_empty());
    }

    #[test]
    fn unwritable_output_path_exit_one_stdout_empty_stderr_non_empty() {
        let path = temp_path("no-such-dir").join("output.txt");
        let (code, out, err) = drive(&["-o", path.to_str().unwrap(), "-i", "POINT (1 2)"], "");
        assert_eq!(code, 1);
        assert!(out.is_empty());
        assert!(!err.is_empty());
    }

    #[test]
    fn unknown_flag_exit_one_stdout_empty_usage_on_stderr() {
        let (code, out, err) = drive(&["--bogus"], "");
        assert_eq!(code, 1);
        assert!(out.is_empty());
        assert!(err.contains("--input"), "{err}");
        assert_eq!(err.matches("Usage:").count(), 1, "{err}");
    }
}

mod verify_tests {
    use super::*;

    /// Drives `run` against in-memory sinks and returns (exit code, stdout, stderr).
    fn drive(argv: &[&str]) -> (i32, String, String) {
        let (mut out, mut err) = (Vec::new(), Vec::new());
        let mut read_stdin = || Ok(String::new());
        let code = run(&args(argv), &mut out, &mut err, &mut read_stdin);
        (
            code,
            String::from_utf8(out).unwrap(),
            String::from_utf8(err).unwrap(),
        )
    }

    /// A square, whose interior point is interior to it.
    const SQUARE: &str = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))";

    /// A polygon whose hole encloses its shell. The widest scan-line section
    /// then lies outside the shell, so the algorithm returns a point that is
    /// genuinely off the geometry — the one input shape that reaches exit 2.
    const HOLE_LARGER_THAN_SHELL: &str =
        "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (-5 -5, 15 -5, 15 15, -5 15, -5 -5))";

    /// One record per outcome. The zero-area polygon comes first and the square
    /// second, so the input order is deliberately not the order the summary
    /// declares its outcomes in: a summary built from first-seen order would
    /// print `on-geometry` before `interior` and fail this.
    const ONE_OF_EACH: &str = r#"{"type":"FeatureCollection","features":[
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[10,10],[10,10],[10,10],[10,10]]]}},
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[
            [[0,0],[10,0],[10,10],[0,10],[0,0]],
            [[-5,-5],[15,-5],[15,15],[-5,15],[-5,-5]]]}},
        {"type":"Feature","properties":null,"geometry":null}]}"#;

    #[test]
    fn summarises_a_passing_run_on_stderr_and_exits_zero() {
        let (code, out, err) = drive(&["--verify", "-i", SQUARE]);
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[5,5]}\n");
        assert_eq!(err, "verify: 1 records, 1 interior\n");
    }

    #[test]
    fn leaves_stdout_byte_identical_to_the_same_run_without_the_flag() {
        let (_, plain, _) = drive(&["-i", SQUARE]);
        let (_, verified, _) = drive(&["--verify", "-i", SQUARE]);
        assert_eq!(plain, verified);

        let (_, plain, _) = drive(&["-i", HOLE_LARGER_THAN_SHELL]);
        let (_, verified, _) = drive(&["--verify", "-i", HOLE_LARGER_THAN_SHELL]);
        assert_eq!(plain, verified);
    }

    #[test]
    fn names_the_failing_record_and_exits_two() {
        let (code, out, err) = drive(&["--verify", "-i", HOLE_LARGER_THAN_SHELL]);
        assert_eq!(code, 2);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[-2.5,5]}\n");
        assert_eq!(
            err,
            "verify: 1 records, 1 off-geometry\nverify: record 1: off-geometry\n"
        );
    }

    #[test]
    fn lists_each_outcome_that_occurred_in_declaration_order() {
        let (code, _, err) = drive(&["--verify", "-i", ONE_OF_EACH]);
        assert_eq!(code, 2);
        assert_eq!(
            err,
            "verify: 4 records, 1 interior, 1 on-geometry, 1 off-geometry, 1 unverifiable\n\
             verify: record 3: off-geometry\n"
        );
    }

    /// An unverifiable record is not a failure: it gets no line of its own and
    /// does not change the exit code.
    #[test]
    fn an_unverifiable_record_alone_still_exits_zero() {
        let (code, _, err) = drive(&[
            "--verify",
            "-i",
            r#"{"type":"Feature","properties":null,"geometry":null}"#,
        ]);
        assert_eq!(code, 0);
        assert_eq!(err, "verify: 1 records, 1 unverifiable\n");
    }

    #[test]
    fn reports_zero_records_without_any_outcome_words() {
        let (code, _, err) = drive(&[
            "--verify",
            "-i",
            r#"{"type":"FeatureCollection","features":[]}"#,
        ]);
        assert_eq!(code, 0);
        assert_eq!(err, "verify: 0 records\n");
    }

    #[test]
    fn quiet_makes_a_passing_verified_run_completely_silent() {
        let (code, out, err) = drive(&["--verify", "--quiet", "-i", SQUARE]);
        assert_eq!(code, 0);
        assert!(out.is_empty());
        assert!(err.is_empty());
    }

    #[test]
    fn quiet_keeps_the_failure_line_and_the_exit_code() {
        let (code, out, err) = drive(&["--verify", "--quiet", "-i", HOLE_LARGER_THAN_SHELL]);
        assert_eq!(code, 2);
        assert!(out.is_empty());
        assert_eq!(err, "verify: record 1: off-geometry\n");
    }
}

mod centroid_first_tests {
    use super::*;

    /// Drives `run` against in-memory sinks and returns (exit code, stdout, stderr).
    fn drive(argv: &[&str]) -> (i32, String, String) {
        let (mut out, mut err) = (Vec::new(), Vec::new());
        let mut read_stdin = || Ok(String::new());
        let code = run(&args(argv), &mut out, &mut err, &mut read_stdin);
        (
            code,
            String::from_utf8(out).unwrap(),
            String::from_utf8(err).unwrap(),
        )
    }

    /// A right triangle. Its centroid is inside it and is not the point the
    /// scanline picks, so it is the shape that shows the flag doing something.
    const TRIANGLE: &str = "POLYGON ((0 0, 10 0, 0 10, 0 0))";
    const TRIANGLE_CENTROID: &str =
        "{\"type\":\"Point\",\"coordinates\":[3.333333333333333,3.333333333333333]}\n";

    /// A square with a central hole. Its centroid is in the hole, so the flag
    /// changes nothing here.
    const DONUT: &str = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 7 3, 7 7, 3 7, 3 3))";

    /// The polygon whose hole encloses its shell, the one input that reaches
    /// exit 2 under --verify.
    const HOLE_LARGER_THAN_SHELL: &str =
        "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (-5 -5, 15 -5, 15 15, -5 15, -5 -5))";

    #[test]
    fn returns_the_centroid_where_the_algorithm_returns_something_else() {
        let (code, out, err) = drive(&["-i", TRIANGLE, "-c"]);
        assert_eq!(code, 0);
        assert_eq!(out, TRIANGLE_CENTROID);
        assert!(err.is_empty());
    }

    #[test]
    fn skips_an_empty_member_of_a_multi_polygon_when_taking_the_centroid() {
        let (code, out, _) = drive(&["-i", "MULTIPOLYGON (EMPTY, ((0 0, 4 0, 4 4, 0 0)))", "-c"]);
        assert_eq!(code, 0);
        assert_eq!(
            out,
            "{\"type\":\"Point\",\"coordinates\":[2.6666666666666665,1.3333333333333333]}\n"
        );
    }

    #[test]
    fn skips_an_empty_hole_when_taking_the_centroid() {
        let (code, out, _) = drive(&[
            "-i",
            "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), EMPTY, (2 2, 4 2, 4 4, 2 4, 2 2))",
            "-c",
        ]);
        assert_eq!(code, 0);
        assert_eq!(
            out,
            "{\"type\":\"Point\",\"coordinates\":[5.083333333333333,5.083333333333333]}\n"
        );
    }

    #[test]
    fn the_long_spelling_is_the_same_flag() {
        let (code, out, _) = drive(&["-i", TRIANGLE, "--centroid-first"]);
        assert_eq!(code, 0);
        assert_eq!(out, TRIANGLE_CENTROID);
    }

    #[test]
    fn without_the_flag_the_point_is_the_algorithms_own() {
        let (code, out, _) = drive(&["-i", TRIANGLE]);
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[2.5,5]}\n");
    }

    #[test]
    fn falls_back_when_the_centroid_is_in_a_hole() {
        let (code, out, _) = drive(&["-i", DONUT, "-c"]);
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[1.5,5]}\n");
    }

    #[test]
    fn leaves_a_lineal_record_to_the_algorithm() {
        let (code, out, _) = drive(&["-i", "LINESTRING (0 0, 10 10)", "-c"]);
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[0,0]}\n");
    }

    #[test]
    fn applies_to_every_record_of_a_feature_collection() {
        let (code, out, _) = drive(&[
            "-i",
            r#"{"type":"FeatureCollection","features":[
                {"type":"Feature","properties":{"n":1},
                 "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[0,10],[0,0]]]}},
                {"type":"Feature","properties":{"n":2},
                 "geometry":{"type":"LineString","coordinates":[[0,0],[10,10]]}}]}"#,
            "-c",
        ]);
        assert_eq!(code, 0);
        assert!(
            out.contains("\"coordinates\":[3.333333333333333,3.333333333333333]"),
            "{out}"
        );
        assert!(out.contains("\"coordinates\":[0,0]"), "{out}");
        assert_eq!(out.matches("\"type\":\"Feature\"").count(), 2, "{out}");
    }

    #[test]
    fn format_wkt_writes_the_centroid() {
        let (code, out, _) = drive(&["-i", TRIANGLE, "-c", "-f", "wkt"]);
        assert_eq!(code, 0);
        assert_eq!(out, "POINT (3.333333333333333 3.333333333333333)\n");
    }

    #[test]
    fn quiet_still_suppresses_the_result() {
        let (code, out, err) = drive(&["-i", TRIANGLE, "-c", "-q"]);
        assert_eq!(code, 0);
        assert!(out.is_empty());
        assert!(err.is_empty());
    }

    #[test]
    fn verify_checks_the_centroid_it_produced() {
        let (code, out, err) = drive(&["-i", TRIANGLE, "-c", "-v"]);
        assert_eq!(code, 0);
        assert_eq!(out, TRIANGLE_CENTROID);
        assert_eq!(err, "verify: 1 records, 1 interior\n");
    }

    #[test]
    fn verify_checks_the_fallback_when_the_centroid_was_rejected() {
        let (code, out, err) = drive(&["-i", DONUT, "-c", "-v"]);
        assert_eq!(code, 0);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[1.5,5]}\n");
        assert_eq!(err, "verify: 1 records, 1 interior\n");
    }

    /// The two flags do not interfere. This polygon's centroid locates as
    /// EXTERIOR, so -c falls straight through, and --verify then rejects the
    /// algorithm's own point exactly as it does without -c.
    #[test]
    fn verify_still_exits_two_on_the_polygon_whose_hole_swallows_its_shell() {
        let (code, out, err) = drive(&["-i", HOLE_LARGER_THAN_SHELL, "-c", "-v"]);
        assert_eq!(code, 2);
        assert_eq!(out, "{\"type\":\"Point\",\"coordinates\":[-2.5,5]}\n");
        assert_eq!(
            err,
            "verify: 1 records, 1 off-geometry\nverify: record 1: off-geometry\n"
        );
    }
}

mod time_tests {
    use super::*;

    /// Drives `run` against in-memory sinks and returns (exit code, stdout, stderr).
    fn drive(argv: &[&str]) -> (i32, String, String) {
        let (mut out, mut err) = (Vec::new(), Vec::new());
        let mut read_stdin = || Ok(String::new());
        let code = run(&args(argv), &mut out, &mut err, &mut read_stdin);
        (
            code,
            String::from_utf8(out).unwrap(),
            String::from_utf8(err).unwrap(),
        )
    }

    const SQUARE: &str = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))";

    /// The one input shape that reaches exit 2, so the timing line can be
    /// checked against a failing verification rather than only a passing one.
    const HOLE_LARGER_THAN_SHELL: &str =
        "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (-5 -5, 15 -5, 15 15, -5 15, -5 -5))";

    const TWO_FEATURES: &str = r#"{"type":"FeatureCollection","features":[
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
        {"type":"Feature","properties":null,"geometry":null}]}"#;

    /// `12.3 ms` — digits, exactly one decimal place, then the unit.
    fn is_millis(text: &str) -> bool {
        let Some(number) = text.strip_suffix(" ms") else {
            return false;
        };
        let Some((whole, fraction)) = number.split_once('.') else {
            return false;
        };
        !whole.is_empty()
            && whole.bytes().all(|b| b.is_ascii_digit())
            && fraction.len() == 1
            && fraction.bytes().all(|b| b.is_ascii_digit())
    }

    /// Splits the `--time` line into its record count and the phases it names,
    /// in order. Each duration is checked for shape and then dropped: asserting
    /// a number would make the suite fail on a slow machine rather than on a bug.
    fn time_line(err: &str) -> (usize, Vec<String>) {
        let line = err
            .lines()
            .find(|line| line.starts_with("time: "))
            .unwrap_or_else(|| panic!("no time line in {err:?}"));
        let rest = line.strip_prefix("time: ").unwrap();
        let (count, segments) = rest
            .split_once(" records, ")
            .unwrap_or_else(|| panic!("unexpected time line {line:?}"));
        let phases = segments
            .split(", ")
            .map(|segment| {
                let (name, duration) = segment
                    .split_once(' ')
                    .unwrap_or_else(|| panic!("unexpected segment {segment:?}"));
                assert!(is_millis(duration), "unexpected duration in {segment:?}");
                name.to_string()
            })
            .collect();
        (count.parse().unwrap(), phases)
    }

    #[test]
    fn names_read_compute_write_and_total_in_that_order() {
        let (code, _, err) = drive(&["-i", SQUARE, "-t"]);
        assert_eq!(code, 0);
        let (records, phases) = time_line(&err);
        assert_eq!(records, 1);
        assert_eq!(phases, ["read", "compute", "write", "total"]);
    }

    #[test]
    fn leaves_stdout_exactly_as_it_was_without_the_flag() {
        let (_, plain, _) = drive(&["-i", TWO_FEATURES]);
        let (_, timed, _) = drive(&["-i", TWO_FEATURES, "-t"]);
        assert_eq!(timed, plain);
    }

    #[test]
    fn drops_the_write_phase_under_quiet() {
        let (code, out, err) = drive(&["-i", SQUARE, "-t", "-q"]);
        assert_eq!(code, 0);
        assert!(out.is_empty());
        assert_eq!(time_line(&err).1, ["read", "compute", "total"]);
    }

    #[test]
    fn adds_a_verify_phase_between_compute_and_write() {
        let (code, _, err) = drive(&["-i", SQUARE, "-t", "-v"]);
        assert_eq!(code, 0);
        assert_eq!(
            time_line(&err).1,
            ["read", "compute", "verify", "write", "total"]
        );
    }

    #[test]
    fn prints_its_line_after_the_verification_lines_and_keeps_their_exit_code() {
        let (code, _, err) = drive(&["-i", HOLE_LARGER_THAN_SHELL, "-t", "-v"]);
        assert_eq!(code, 2);
        let lines: Vec<&str> = err.lines().collect();
        assert_eq!(
            lines[..2],
            [
                "verify: 1 records, 1 off-geometry",
                "verify: record 1: off-geometry"
            ]
        );
        assert_eq!(lines.len(), 3);
        assert!(lines[2].starts_with("time: "));
    }

    #[test]
    fn counts_every_record_of_a_feature_collection() {
        let (code, _, err) = drive(&["-i", TWO_FEATURES, "-t"]);
        assert_eq!(code, 0);
        assert_eq!(time_line(&err).0, 2);
    }

    #[test]
    fn says_nothing_about_time_when_the_input_could_not_be_read() {
        let (code, _, err) = drive(&["-i", "NOTAGEOM (1 2)", "-t"]);
        assert_eq!(code, 1);
        assert!(!err.contains("time: "));
    }
}
