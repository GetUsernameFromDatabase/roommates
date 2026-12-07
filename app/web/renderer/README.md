# Renderer

Lets gin render templ components. `New` wraps a component and a status as a
gin render (used by `handlers.RenderTemplStatus` and the middleware), and
`ReplaceGinRenderer` makes `ctx.HTML` accept templ components too
([cmd/server/routes.go](../../cmd/server/routes.go)).

Based on [gin integration with templ](https://templ.guide/integrations/web-frameworks/#gin)
and its
[example renderer](https://github.com/a-h/templ/blob/main/examples/integration-gin/gintemplrenderer/renderer.go).
