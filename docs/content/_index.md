---
title: "golang-rpg-textbox"
type: docs
bookToc: false
---

# golang-rpg-textbox

`golang-rpg-textbox` renders multi-page RPG dialogue windows with nine-slice frames, avatars, nameplates, interactive hit maps, and Unicode-safe progressive reveal animations.

- **Pre-layout grapheme reveal (`LetterByLetterAnimation`):** Reveals extended grapheme clusters and atomic inline objects without rewrapping or resizing mid-animation.
- **Non-mutating fit measurement (`MeasureFit`):** Query preferred size, line count, page count, and overflow before rendering.
- **Composable themes & wrappers:** Pair `theme/simple`, `theme/fromdirpng`, or `theme/dynamic` (`go-pattern` DSL) with any `TextWrapper` or `wordwrap.Boxer`.

## Start Here

- [Getting Started]({{< relref "/docs/getting-started" >}})
- [Tutorials]({{< relref "/docs/tutorials" >}})
- [How-To Guides]({{< relref "/docs/how-to" >}})
- [Architecture & Concepts]({{< relref "/docs/concepts" >}})
- [API Reference on pkg.go.dev](https://pkg.go.dev/github.com/arran4/golang-rpg-textbox)
