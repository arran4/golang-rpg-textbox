# AGENTS.md — `arran4/golang-rpg-textbox`

Guidance for contributors and coding agents working in this repository.

## Architectural Boundaries
- Keep `golang-rpg-textbox` loosely coupled: accept `TextWrapper`, `wordwrap.Boxer`, and `theme.Theme` / `theme.Frame` interfaces rather than requiring concrete rich-text types or Ebiten/UI dependencies.
- `LetterByLetterAnimation` must lay out the complete page before progressive reveal and segment text by Unicode extended grapheme clusters (`GraphemeSegmenter` / `rivo/uniseg`) across consecutive text boxes.
- `MeasureFit` must remain strictly non-mutating with respect to `TextBox` pagination and animation state.
- `AlphaSourceImageMapper` and overlay outputs must maintain premultiplied RGBA64 alpha invariants.

## Generated Files & Verification
- `cmd/rpgtextbox` is generated via `arran4/go-subcommand` (`go generate ./cli/...`). Never hand-edit generated files.
- Always validate with `GOWORK=off go test -race ./...` and `GOWORK=off go vet ./...`.
