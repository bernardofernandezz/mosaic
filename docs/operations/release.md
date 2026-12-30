# Release

The version inside the program comes from the Git tag. There is no constant to edit.

Before v1.0.0 every release takes the next number, whether it adds or fixes: v0.0.1, v0.0.2, v0.0.3. Any of them may
break the API, the JSON or the configuration, and the changelog says so. From v1.0.0 on, MOSAIC follows
[Semantic Versioning](https://semver.org): PATCH fixes, MINOR adds, MAJOR breaks.

1. Check that the last CI run on `main` passed.
2. In [CHANGELOG.md](../../CHANGELOG.md), move the entries under `Unreleased` to the new version and write the date.
   In the table of the [roadmap](../roadmap.md), do the same with its state, and the version after it is `Next`.
   If the release takes a number that was planned for something else, move the planned versions up by one, there and
   wherever else they are named.
   Commit it: `docs: prepare v0.0.2`.
3. Tag the commit and push the tag:

   ```sh
   git tag -a v0.0.2 -m v0.0.2
   git push origin v0.0.2
   ```

The release workflow runs all of [CI](development.md#ci) on the tag, with the tests on every system and processor. Only
then does it check that the changelog describes the version, and publish the files that CI built: the programs, their
checksums and the licences of the libraries inside them. In a public repository it also signs where they come from. The
job that may write to the repository runs no code from it.

The [install scripts](../../scripts) find the new version by themselves. They rely on the names of the files, so a new
name needs a change there. People run them from `main`: a change reaches everybody as soon as it is merged, and it has to
work with the releases that exist.

`make release` writes the same files to `dist/`, so you can look at them before you push the tag. Builds are
reproducible: the same commit and Go version give the same bytes.

The website offers the files of one version. After a release, set `version` in `site/apps/web/src/lib/links.ts`.
