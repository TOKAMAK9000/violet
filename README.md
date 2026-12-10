# Violet

A quiet, local-first native Markdown writing workspace written in Go (`CGO_ENABLED=0`), forked from [Incipit](https://github.com/caelyreth/incipit).

Violet keeps Incipit's native live-shaping editor engine (`internal/editor` + `internal/ui/page`) intact — live Markdown shaping, TeX/Typst formulas, language-highlighted code panels, tables, typewriter mode, smart typography, CJK punctuation/segmentation, macOS spelling/predictions, custom themes, and PDF export — while replacing its SQLite notebook / Field / Tray / Inbox model with a traditional folder-based workspace:

- **Pure `.md` files on disk** with relative image assets stored in `./<filename>_assets/`.
- **Collapsible file-tree sidebar**: open any local folder, create/rename/move/trash files and directories (with undo), switch recent workspaces, search across files, and jump via Quick Open (`⌘P`).
- **Tabs & split panes**, outline tick-rail, in-file find, floating formatting dock, and customizable **editor background images** (translucent wallpaper with veil opacity control, terminal-style).

## Development

```sh
go tool fetch && go test ./...
go run ./cmd/violet
```

## License & Attribution

Forked from [Incipit](https://github.com/caelyreth/incipit) (`Copyright © 2026 Yu (Caelyreth)`).

- **Source code:** [AGPL-3.0-only](LICENSE).
- **Brand & artwork:** All upstream Incipit brand marks and artwork under `assets/profile.icon` have been removed and replaced with original Violet artwork in `assets/violet.icon`.
- **Third-party notices:** Preserved in `internal/text/wordseg/LICENSES`, `internal/ui/components/icons/LICENSE`, and `internal/ui/theme/fonts/OFL.txt`.
