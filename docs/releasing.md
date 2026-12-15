# Releasing

Three independent release series live in this repository, one per language. Each is started by
pushing a tag, and each publishes with no stored credential — npm and crates.io both authenticate the
workflow run itself through OIDC trusted publishing; the Go series has no registry credential at all.

| Series | Tag     | Workflow                           | Publishes to                                        |
| ------ | ------- | ---------------------------------- | --------------------------------------------------- |
| npm    | `js/v*` | `.github/workflows/release-js.yml` | npm `interior-point` + a GitHub Release             |
| crate  | `rs/v*` | `.github/workflows/release-rs.yml` | crates.io `interior-point` + a GitHub Release       |
| module | `go/v*` | `.github/workflows/release-go.yml` | the Go module proxy (pkg.go.dev) + a GitHub Release |

The three are deliberately separate files. npm and crates.io record the **workflow filename** as part
of the trust relationship, so renaming either of their workflows means re-registering at that registry.

## Before tagging

Three things must be true on `main` at the commit you tag. The workflows check the first two and
refuse to publish if either is wrong.

1. **The manifest version equals the tag version.** `js/v1.0.0` requires `js/package.json` at
   `1.0.0`; `rs/v1.0.0` requires `[workspace.package] version` in `rs/Cargo.toml` at `1.0.0`. The rs
   side is read through `cargo metadata`, so what is compared is the resolved value that ships.
   Bump the Rust version with `cargo` rather than by hand so `rs/Cargo.lock` moves with it.
2. **The changelog has a closed, non-empty section for that version.** Promote `## [Unreleased]` to
   `## [1.0.0] - YYYY-MM-DD` and leave a new empty `## [Unreleased]` above it. That section becomes
   the body of the GitHub Release, extracted by `scripts/changelog-section.mjs`. An absent or empty
   section fails the run before anything reaches a registry.
3. **The commit is on `main`.** Tag the merged commit, not a branch head, so the released tree and
   the tag agree.

Go has no manifest version, so check 1 does not apply to `go/v*`: the changelog section is the only
version check the Go series has. The three series share one version number, and the first Go tag takes
the js/rs number current when it is cut. `go/LICENSE` and `go/LICENSE_EDLv1.txt` are copies of the
root files, so the module zip carries them; keep them identical to the root.

Promoting the changelog heading is a human step on purpose: a tag-triggered workflow that rewrote
`main` would leave the released tree different from the tree the tag points at.

## Tagging

```bash
git tag rs/v1.0.0 && git push origin rs/v1.0.0
git tag js/v1.0.0 && git push origin js/v1.0.0
git tag go/v1.0.0 && git push origin go/v1.0.0
```

Nothing else starts a release. `ci.yml` runs on pushes and pull requests and publishes nothing.

## What runs

Every workflow begins by calling the same reusable test workflow a pull request uses
(`test-js.yml` / `test-rs.yml` / `test-go.yml`), so a release cannot be checked more loosely than a PR.

**npm** — one job after the tests, held at the `release-npm` environment until approved:
version check, changelog read, build, `npm publish --dry-run`, `npm publish --provenance`,
`npm pack`, attestation over the packed tarball, then the Release.

**crate** — after the tests, two jobs run side by side. `build-binaries` compiles five targets
natively and uploads each as an artifact. `publish-crate` is held at the `release-crates`
environment until approved, then runs the version check, the changelog check, `cargo package` and
`cargo publish`, and uploads the packed `.crate`. `cargo package` stands where the npm side has
both `npm publish --dry-run` and `npm pack`: it compiles the crate from the packed copy the way a
dry run does, and it is the only one of the two commands that leaves the archive under
`target/package/` — `cargo publish` uploads from a temporary directory of its own. A final job
collects every artifact, writes `SHA256SUMS`, attests the six files, and creates the Release.

**module** — one job after the tests, with no environment gate: the version from the tag, the
changelog check, then the CLI cross-compiled for five targets on one runner (Go needs no cgo, so no
native runners), `SHA256SUMS` and an attestation over the five archives. It then asks
`proxy.golang.org` for the version, which makes the proxy fetch it from the tag and pkg.go.dev list
it, and creates the Release.

The GitHub Release is created **last** in all three, after the registry has accepted the version.
Registries refuse to accept a version twice, so the irreversible step goes first: if the Release
step fails, the package is out and the Release can be made by hand, which is the recoverable
direction.

## Approving

The npm and crate publish jobs stop at an environment gate. Open the run in the Actions tab and
review the pending deployment. Nothing is sent to a registry before that approval.

The Go series has no gate: **the tag push itself is the publish**. Anyone can ask the proxy for a
pushed tag, and once it has fetched a version it serves it forever, so everything in
[Before tagging](#before-tagging) must hold before the tag is pushed.

## Pre-releases

A version containing `-` is treated as a pre-release by all three workflows, decided from the
manifest version alone (from the tag, for Go):

- npm publishes under the `next` dist-tag, leaving `latest` alone.
- crates.io needs no flag — a pre-release is excluded from ordinary version resolution already.
- Go needs none either — `@latest` prefers the newest release over any pre-release, and returns a
  pre-release only when no release exists.
- The GitHub Release is marked as a pre-release.

There is no promotion step. To turn `1.0.0-rc.1` into `1.0.0`, bump the manifest, move the changelog
heading, and push a new tag. Go has no manifest version, so there it is the changelog heading and
the tag alone. Re-tagging an existing published version is not possible, and npm's
dist-tag command does not work under OIDC.

## When something fails

- **Before the registry accepted anything** — fix the cause, delete the tag locally and remotely,
  and push it again. For Go this holds only while the proxy has not fetched the version, which
  anyone can make it do once the tag is pushed.
- **After the registry accepted it, Release creation failed** — the package is published. Re-run the
  failed job, or create the Release by hand from the changelog section. Do not bump the version.
- **A bad version was published** — `cargo yank` on crates.io; on npm, deprecate, or unpublish
  within 72 hours. Neither registry frees the version number for reuse. Release the fix as a new
  version.
- **A bad Go version was fetched by the proxy** — it cannot be replaced or deleted. Release a new
  version, and retract the bad one with a `retract` directive in `go/go.mod` in that release.

## One-time setup

Done once by hand, outside CI. It has to be redone if the repository moves or a workflow file is
renamed, and the first release cannot succeed until all three are in place.

1. **Two GitHub Environments**, `release-npm` and `release-crates`, each with the repository owner
   as a required reviewer, and with `js/v*` / `rs/v*` added under _Deployment branches and tags_.
   This last part is easy to miss — with a protection rule in place the default may allow branches
   only, and a tag-triggered job then never reaches the environment.
2. **A trusted publisher on npm** for `interior-point`: GitHub Actions, owner `sanak`, repository
   `interior-point`, workflow `release-js.yml`, environment `release-npm`. A package accepts exactly
   one.
3. **A trusted publisher on crates.io** for `interior-point`: the same owner and repository, workflow
   `release-rs.yml`, environment `release-crates`.

The workflow files must already be on `main` before registering, since both registrations match on a
filename that has to exist.

Nothing is needed for Go: the module proxy and pkg.go.dev need no account or registration.
