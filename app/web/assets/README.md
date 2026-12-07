# Assets

CSS, scripts, fonts and icons. Everything the browser loads is embedded into
the binary ([assets.go](assets.go)).

| Path | What |
| --- | --- |
| `globals.css` | Tailwind input: imports, theme, our `@utility` classes |
| `themes/` | the app's themes, imported by `globals.css` |
| `public/*.js` | our own page scripts |
| `public/output.css` | Tailwind output (generated) |
| `public/js/` | shadcn-templ script bundle (generated) |
| `public/lib/`, `public/fonts/` | third-party files (downloaded) |
| `pwa/`, `favicon/` | service worker, icons |

Generated and downloaded files are not committed. `URL` adds a content hash
to a file's address, so the browser keeps it until it changes.

## Third-party files

`task vendor` downloads them from jsdelivr into `public/lib/` and
`public/fonts/`: htmx and its SSE extension, turndown with its GFM plugin,
emoji-picker-element with its data, and two fonts. `task dev` does not fetch
them. `tw-animate.css` and `shadcn-tailwind.css` are written by
`shadcn-templ add`/`init` instead.

- `vendor.json` pins each npm package and maps its files to paths here
- `vendor.lock.json` holds their sha256; a download that does not match fails
- `go run ./tools/vendor-assets --check` lists packages with a newer version
- `go run ./tools/vendor-assets --update [pkg...]` moves them to the latest;
  editing a version in `vendor.json` and running `task vendor` works too
