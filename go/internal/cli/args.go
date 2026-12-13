// Flag declarations and parsing for the interior-point CLI. The loop is hand-written because the
// standard flag package neither clusters short flags nor rejects a single-dash long name.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package cli

import "strings"

// OutputFormat is the --format value.
type OutputFormat int

const (
	GeoJSON OutputFormat = iota
	WKT
)

// CliOptions is the parsed command line.
type CliOptions struct {
	Input         *string
	Format        OutputFormat
	Output        *string
	Verify        bool
	CentroidFirst bool
	Time          bool
	Quiet         bool
	Help          bool
}

// UsageError is a bad command line: an unknown flag, a positional argument, or an unrecognised value.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

const helpText = `Compute an interior point of each input geometry.

Usage: interior-point [OPTIONS]

Options:
  -i, --input <geom|file>  WKT literal, GeoJSON literal, or a path. Defaults to stdin
  -f, --format <fmt>       Output format: geojson (default) or wkt [default: geojson] [possible values: geojson, wkt]
  -o, --output <file>      Write to a file instead of stdout
  -v, --verify             Check each result against its input geometry
  -c, --centroid-first     Prefer the centroid when it lies inside
  -t, --time               Report elapsed time per phase on stderr
  -q, --quiet              Suppress the result; exit code only
  -h, --help               Print this help
`

// HelpText is the --help output, trailing newline included.
func HelpText() string { return helpText }

// flagSpec describes one flag; valueName is empty for a boolean flag.
type flagSpec struct {
	short     byte
	long      string
	valueName string
}

var flagSpecs = []flagSpec{
	{'i', "input", "geom|file"},
	{'f', "format", "fmt"},
	{'o', "output", "file"},
	{'v', "verify", ""},
	{'c', "centroid-first", ""},
	{'t', "time", ""},
	{'q', "quiet", ""},
	{'h', "help", ""},
}

func (f flagSpec) display() string {
	if f.valueName == "" {
		return "--" + f.long
	}
	return "--" + f.long + " <" + f.valueName + ">"
}

func unexpected(arg string) error {
	return &UsageError{"unexpected argument '" + arg + "' found"}
}

// ParseCliArgs parses argv, which excludes the program name. A repeated flag keeps its last occurrence.
func ParseCliArgs(argv []string) (CliOptions, error) {
	opts := CliOptions{Format: GeoJSON}

	apply := func(f flagSpec, value string) error {
		switch f.long {
		case "input":
			opts.Input = &value
		case "output":
			opts.Output = &value
		case "format":
			switch value {
			case "geojson":
				opts.Format = GeoJSON
			case "wkt":
				opts.Format = WKT
			default:
				return &UsageError{"invalid value '" + value + "' for '" + f.display() + "'"}
			}
		case "verify":
			opts.Verify = true
		case "centroid-first":
			opts.CentroidFirst = true
		case "time":
			opts.Time = true
		case "quiet":
			opts.Quiet = true
		case "help":
			opts.Help = true
		}
		return nil
	}

	// nextValue takes the argument after a value flag, which must not look like a flag itself.
	nextValue := func(f flagSpec, i *int) (string, error) {
		if *i+1 >= len(argv) || (len(argv[*i+1]) > 1 && argv[*i+1][0] == '-') {
			return "", &UsageError{"a value is required for '" + f.display() + "' but none was supplied"}
		}
		*i++
		return argv[*i], nil
	}

	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "--":
			if i+1 < len(argv) {
				return opts, unexpected(argv[i+1])
			}
		case strings.HasPrefix(arg, "--"):
			name, value, hasValue := strings.Cut(arg[2:], "=")
			var spec *flagSpec
			for k := range flagSpecs {
				if flagSpecs[k].long == name {
					spec = &flagSpecs[k]
				}
			}
			if spec == nil {
				return opts, unexpected(arg)
			}
			if spec.valueName == "" {
				if hasValue {
					return opts, &UsageError{"unexpected value '" + value + "' for '--" + spec.long + "' found; no more were expected"}
				}
				_ = apply(*spec, "")
				continue
			}
			if !hasValue {
				var err error
				if value, err = nextValue(*spec, &i); err != nil {
					return opts, err
				}
			}
			if err := apply(*spec, value); err != nil {
				return opts, err
			}
		case len(arg) > 1 && arg[0] == '-':
			for j := 1; j < len(arg); j++ {
				var spec *flagSpec
				for k := range flagSpecs {
					if flagSpecs[k].short == arg[j] {
						spec = &flagSpecs[k]
					}
				}
				if spec == nil {
					return opts, unexpected("-" + string(arg[j]))
				}
				if spec.valueName == "" {
					_ = apply(*spec, "")
					continue
				}
				value := strings.TrimPrefix(arg[j+1:], "=")
				if j+1 == len(arg) {
					var err error
					if value, err = nextValue(*spec, &i); err != nil {
						return opts, err
					}
				}
				if err := apply(*spec, value); err != nil {
					return opts, err
				}
				break
			}
		default:
			return opts, unexpected(arg)
		}
	}
	return opts, nil
}
