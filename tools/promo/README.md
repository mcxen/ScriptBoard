# ScriptBoard — Your desktop, scripted.

Render the 30-second English trailer from the repository root using the Go version in `go.mod` and the pinned MyGo `plugins/render` package.

```sh
go run ./tools/promo -samples 4 -o ScriptBoard-EN.mp4
go run ./tools/promo -still 28.9 -o ScriptBoard-cover.png
```

The video uses 2560 × 1080 pixels at 30 fps with stereo sound. For a faster 1280 × 540 draft, add `-scale 1 -samples 1`. The default encoder is the platform encoder. The master was rendered on macOS with Metal.

`main.go` controls the edit and English titles. `optics.go` shades the signal field, metallic Bento mark and perspective views. `flight.go` draws the particles. `score.go` synthesizes the music and sound effects at 48 kHz.

The PNGs in `assets/` are offline ScriptBoard renders with sample data. The menu panels use the built-in templates and an English adaptation of [Pulse](../../docs/examples/pulse.bar). The two Home views use a custom six-widget layout. The camera moves and transitions are part of the film. Rendering needs no running ScriptBoard instance or network access once Go dependencies are available.

## Community widgets

Use `-community` for the separate 48-second English film. It follows a topic through Card, Panel and Detail, then shows IP masking, a city map, a forecast and account options. The original 30-second film remains the default.

```sh
go run ./tools/promo -community -samples 4 -o ScriptBoard-Community-EN.mp4
go run ./tools/promo -community -still 44.16 -o ScriptBoard-Community-cover.png
```

`community.go` animates the windows, pointer and titles. `community_score.go` generates a separate score and click effects. `community/` contains offline captures from ScriptBoard and the Market widgets. See the [shot list and widget selection](../../docs/community-film.md) for the source versions and scope of the demonstrations.
