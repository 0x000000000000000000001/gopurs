# Examples

Each example includes its PureScript sources, a build script (`tools/build.mjs`)
and a checked-in release Go project under `output/` that you can browse directly
or compile and run with Go alone.

| Example | Custom Go FFI | What it shows |
| --- | --- | --- |
| [hello-world](hello-world/README.md) | No | Minimal pure PureScript program printing `Hello from gopurs` and `2 + 2 = 4` using `prelude`, `effect` and `console`. |
| [hello-ffi](hello-ffi/README.md) | Yes | Same output (`Hello from gopurs` and `2 + 2 = 4`) calling ordinary Go functions (`Greet`, `AddInts`, `PrintLine`) with no `gopurs_runtime` imports and no `console` port. |
| [task-list-api](task-list-api/README.md) | Yes | Complete REST API combining PureScript routing and Argonaut JSON with Go `net/http`, SQLite persistence and graceful shutdown. |
