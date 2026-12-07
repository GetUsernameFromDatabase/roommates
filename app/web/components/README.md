# Components

Shared [templ](https://templ.guide/) components. Use one from here before
writing custom markup.

| Path | What |
| --- | --- |
| `<name>/` folders | [shadcn-templ](https://shadcn-templ.com) components |
| `components.templ` | our own shared components |
| `components-i18n.templ` | translation helpers (`T`, `N`) |
| `scripts.templ` | the `<script>` tags for the component scripts |

- Don't hand-edit the shadcn-templ folders, so they stay easy to update.
  `go tool shadcn-templ add --overwrite` replaces them whole and also wipes
  our edits (translated text, theme variables, lint fixes): read the
  `git diff` of those folders and put back every removed line that was ours.
- Go declarations (`func`, `var`, `const`, `type`) go in a `<name>.go` next to
  the `<name>.templ`, never in the `.templ`; `scripts/lint.sh` checks this.

> [!WARNING]
> Tailwind only finds class names written out in full in the source: a class
> built from pieces (`"bg-" + color`) is missing from `output.css`. Custom
> utilities (`@utility`) go in [globals.css](../assets/globals.css).

Useful links: [htmx](https://htmx.org/docs/),
[ctxi18n](https://github.com/invopop/ctxi18n).
