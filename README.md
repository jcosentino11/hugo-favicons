# hugo-favicons

Auto-generate favicons based on an image

*  `16x16` (circular, browser tab)
*  `32x32` (circular, browser tab)
* `180x180` apple-touch-icon (square, opaque)

<br>
<img width="502" height="90" alt="image" src="https://github.com/user-attachments/assets/59e9e063-afdb-45f3-aa12-e66f9840c1b7" />


## Installation

```toml
[module]
  [[module.imports]]
    path = "github.com/jcosentino11/hugo-favicons"

[params.favicons]
  image = "profile.jpg"    # required
  zoom  = 1.0              # optional: crop tighter than full frame
  boost = false            # optional: contrast/saturation boost for photos
```

### congo

No extra setup needed

### blowfish

No extra setup needed

### hugo-PaperMod

`layouts/partials/extend_head.html`
```
{{ partial "favicons.html" . }}
```

### hugo-coder

`layouts/_partials/head/custom-icons.html`
```
{{ partial "favicons.html" . }}
```

### hugo-theme-stack

`layouts/_partials/head/custom.html`
```
{{ partial "favicons.html" . }}
```

## License

MIT
