# Migrating from v0.2.x

The old `Render(source string, lineWidth, leftPad int, opts ...Options) []byte` 
is gone. The renderer now requires an `io.Writer` and returns errors

```go
// before
result := markdown.Render(string(source), 80, 6)

// after
var buf bytes.Buffer
err := markdown.Render(&buf, []byte(source), 80, 6)
result := buf.Bytes()
```