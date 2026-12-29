# Release

The version inside the program comes from the Git tag. There is no constant to edit.

MOSAIC uses [Semantic Versioning](https://semver.org) with a `v` in front: PATCH fixes, MINOR adds, MAJOR breaks. Before
v1.0.0 a MINOR may break the API, the JSON or the configuration, and the changelog says so.

1. Check that the last CI run on `main` passed on Linux and Windows.
2. In [CHANGELOG.md](../../CHANGELOG.md), move the entries under `Unreleased` to the new version and write the date.
   Commit it: `docs: prepare v0.0.2`.
3. Tag the commit and push the tag:

   ```sh
   git tag -a v0.0.2 -m v0.0.2
   git push origin v0.0.2
   ```

The release workflow runs the tests, builds both systems, checks that the program knows its version and that the
changelog describes it, and publishes the programs with checksums and the licences of the libraries inside them. In a
public repository it also signs where they come from.

`make release` writes the same files to `dist/`, so you can look at them before you push the tag. Builds are
reproducible: the same commit and Go version give the same bytes.

The website offers the files of one version. After a release, set `version` in `site/apps/web/src/lib/links.ts`.
