# Migrating from v0.2.x

## Rendering API

* The old `Render(source string, lineWidth, leftPad int, opts ...Options) []byte`
  is gone. The renderer now requires an `io.Writer` and returns errors:

  ```go
  // before
  result := markdown.Render(string(source), 80, 6)
  
  // after
  var buf bytes.Buffer
  err := markdown.Render(&buf, []byte(source), 80, 6)
  result := buf.Bytes()
  ```

## Parser configuration

* `Extensions()` has been removed. Parsing now uses Goldmark configured with the
GFM extensions (tables, strikethrough, linkify and task lists) and definition
lists. There is currently no exported option to customize parser extensions.

## Renderer and helper API

* `NewRenderer` has been removed. Use `Render` with `Options`.
* `TaskMarker` has been removed. Task list markers are now handled automatically.
