# hugo-favicons

Auto-generate favicons from an image

*  `16x16` and `32x32` browser tab icons
* `180x180` apple-touch-icon
* `192x192` and `512x512` Android icons, linked from a web manifest

<br>
<img width="502" height="90" alt="image" src="https://github.com/user-attachments/assets/59e9e063-afdb-45f3-aa12-e66f9840c1b7" />


## Installation

Requires Hugo 0.146 or later.

```toml
[module]
  [[module.imports]]
    path = "github.com/jcosentino11/hugo-favicons"

[params.favicons]
  image = "profile.jpg"   # in assets/
  shape = "circle"        # or "square"
```

### congo

No extra setup needed

### blowfish

No extra setup needed

### hugo-PaperMod

`layouts/_partials/extend_head.html`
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

## Development

```sh
devbox run just test
```

Builds every example site and checks the generated icons.

## License

MIT
