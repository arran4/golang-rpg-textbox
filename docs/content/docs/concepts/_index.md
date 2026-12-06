---
title: "Concepts & Architecture"
weight: 40
---

# Concepts & Architecture

```mermaid
flowchart LR
    Content["Text / Custom Boxer"] --> Wrapper["TextWrapper (wordwrap / richtext)"]
    Theme["theme.Theme + golang-frame"] --> Layout["SimpleLayout (Frame, Avatar, Name, Chevron, TextRect)"]
    Wrapper --> Pages["Pre-laid-out Pages"]
    Layout --> Pages
    Pages --> Anim["AnimationMode (Grapheme Reveal / BoxByBox / Fade)"]
    Anim --> Img["RGBA Overlay / Interactive UI"]
```

Pre-laying out every page before reveal guarantees that progressive character reveal never shifts line breaks, box dimensions, alignment, or page breaks.
