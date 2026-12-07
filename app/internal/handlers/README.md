# Handlers

The HTTP layer: read the request, call a [service](../services/), render a
templ page or partial. One file per area, `handlers-<area>.go`; the routes
are in [cmd/server/routes.go](../../cmd/server/routes.go).

After an htmx action, keep the user on the page and update only the part that
changed: no `HX-Redirect` or full reload unless something outside `<body>`
changed.

## Helpers in [handlers.go](handlers.go)

| Helper | What it does |
| --- | --- |
| `RenderTempl` | renders a component with status 200 |
| `RenderTemplStatus` | renders with a status; an error keeps the URL |
| `InternalError` | logs with a stack, shows the error page in `<main>` |
| `IsRequestHTMX` | true when the `HX-Request` header is set |
| `Redirect` | htmx: swaps in the page and scrolls to the top |
| `stay` | htmx: swaps in the page, keeps the scroll position |
| `backTo` | `stay` when the form is on that page (keeps `?query`) |
| `stayInPlace` | keeps the scroll position of a boosted swap |
| `reload` | full page load, for `<html lang>`, theme or session |

Without htmx the redirect helpers answer `303 See Other`.

See also: [templ HTTP layer](https://templ.guide/project-structure/project-structure#http-layer).
