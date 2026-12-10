# Violet

A personal fork of [**Incipit**](https://github.com/caelyreth/incipit) by [Yu (Caelyreth)](https://github.com/caelyreth).

## A Note of Thanks

First and foremost, all credit for the extraordinary writing experience belongs to **Incipit** and its original author. Incipit is a genuinely remarkable piece of craftsmanship — its native Go editor engine, typography, live Markdown/TeX/Typst shaping, CJK support, and motion design are a joy to write in.

**If you haven't tried the original [Incipit](https://github.com/caelyreth/incipit), please go try it first.** Many writers will love its thoughtful, calm notebook & Field workflow exactly as designed.

## What Violet Changes

Violet exists only because I personally prefer organizing notes as plain folders and files on disk while keeping Incipit's editing feel intact:

- **Traditional folder workspace**: replaces Incipit's SQLite notebook, Sheets, Inbox, Tray, and Field with a collapsible folder sidebar, tabs, focus-aware split panes, and Quick Open (`⌘P`).
- **Pure Markdown storage**: reads and writes plain `.md` files directly on disk, storing pasted/inserted images in sibling `./<filename>_assets/` directories.
- **Small personal preferences**: optional translucent editor background wallpaper, typewriter mode enabled by default, and single-press Select All (`⌘A` / `Ctrl+A`) for the whole document.
- **Full brand separation**: removes all upstream Incipit brand artwork (`assets/profile.icon`) and auto-update endpoints in full respect of upstream `BRAND.md` and `AGPL-3.0-only`.

## Build

```sh
go tool fetch
go run ./cmd/violet
```

## License

Licensed under **AGPL-3.0-only** ([LICENSE](LICENSE)), derived from [Incipit](https://github.com/caelyreth/incipit) (`Copyright © 2026 Yu (Caelyreth)`). Third-party notices are preserved in place.
