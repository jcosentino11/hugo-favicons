# hugo-favicons

Generates favicon, tab icon, and apple-touch-icon from one source image at Hugo build time. Swap the image, everything regenerates. No CLI, no generated files to commit.

## Install

```toml
[module]
  [[module.imports]]
    path = "github.com/jcosentino11/hugo-favicons"

[params.favicons]
  image = "profile.jpg"
```

```go-html-template
{{ partial "favicons.html" . }}
```

Add that line to your theme's `<head>` extension point:

| Theme | Where |
|---|---|
| [PaperMod](examples/papermod) | `layouts/_partials/extend_head.html` |
| [hugo-coder](examples/coder) | `layouts/_partials/head/custom-icons.html` |
| [hugo-theme-stack](examples/stack) | `layouts/_partials/head/custom.html` |
| [Congo](examples/congo), [Blowfish](examples/blowfish) | auto-detected, no config needed |

If your theme's hook is additive (PaperMod), you'll get duplicate `<link rel="icon">` tags — browsers prefer the more specific one, but override the theme's own icon partial for a single source of truth.

## Config

```toml
[params.favicons]
  image = "profile.jpg"  # required
  zoom  = 0.5             # optional, default 1.0 — crop tighter than full frame
  boost = true             # optional, default false — contrast/saturation boost for photos
```

Emits `16x16`/`32x32` (circular, browser tab) and `180x180` apple-touch-icon (square, opaque). No PWA/manifest icons — out of scope, see below.

## Scope

- **No PWA/manifest icons.** Those route through `site.webmanifest`, which varies per theme/site config too much for a module to safely generate.
- **apple-touch-icon isn't circular.** iOS/Android apply their own mask; a circular icon inside their mask looks wrong.
- **`zoom` defaults to `1.0`.** Never crops more than squaring to the shorter side, so it's never a surprise. Tune per-site once you see the output.

## Testing

```sh
just test
```

Builds every theme in `examples/` and pixel-checks the output (dimensions, real alpha, no flat/degenerate images).

## License

MIT
