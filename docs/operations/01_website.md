# Website

`site` is the landing page and these documents as a website. It is the only part that needs Node and
[Bun](https://bun.sh). `make check` does not cover it, CI does.

```sh
cd site
bun install
bun run dev      # http://localhost:3001
bun run build    # plain files in site/apps/web/out, for any static host
```

## Where the text comes from

The site has no text of its own under `/docs`. It reads the Markdown files in `docs`, and two from outside: `SECURITY.md`
and `benchmarks/README.md`. A link to any other file leads to GitHub. A link to a page that does not exist fails the
build.

- **The menu of the user guide is its [index](../user/README.md#documentation-index).** A heading there starts a group,
  and each line is a page. The other folders are in the order of their file names.
- **The number of a file is not part of its address.** `internals/00_glossary.md` is `/docs/internals/glossary`, so a
  new reading order breaks no link from outside. A new name does.

All of this is in `site/apps/web/src/lib/source.ts`.

## Publishing

[pages.yml](../../.github/workflows/pages.yml) publishes it at <https://bernardofernandezz.github.io/mosaic/> when `site`
or one of these documents changes on `main`. It sets two variables, which another host needs as well:

- `SITE_URL` is the public address without a path, such as `https://bernardofernandezz.github.io`. Without it, link
  previews in chats and on social media point to `localhost` and show no picture.
- `NEXT_PUBLIC_BASE_PATH` is the path, here `/mosaic`. At the root of a host it is not needed. A link in the site needs
  the `Link` of Next.js, which adds the path. A plain `a` element does not, and breaks there.
