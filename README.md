# Violet

[中文](#中文) · [English](#english)

---

## 中文

[**Incipit**](https://github.com/caelyreth/incipit)（原作者 [Yu (Caelyreth)](https://github.com/caelyreth)）的个人衍生版本。

### 致谢

首先，Violet 令人沉醉的写作体验完全归功于原项目 **Incipit** 及其作者的匠心。Incipit 的原生 Go 编辑器引擎、排版质感、实时 Markdown / TeX / Typst 渲染、中日文排版与流畅动效都非常出色。

**如果你还没有体验过原版 [Incipit](https://github.com/caelyreth/incipit)，强烈建议先去试试原作者的版本。** 它的「文库 / 原野」工作流本身非常克制而优雅，值得被更多人喜爱。

### 改动说明

Violet 仅源于个人更习惯以传统文件夹和纯文本的方式管理笔记，同时完整保留 Incipit 的编辑体验：

- **传统文件夹工作区**：以可折叠文件树侧边栏、标签页、焦点感知分栏与快速打开（`⌘P`），替代原有的 SQLite 笔记本、文稿、收件箱、托盘与原野。
- **纯 Markdown 存储**：直接读写本地 `.md` 文件，粘贴/插入的图片自动存放在同级 `./<filename>_assets/` 目录。
- **个人偏好调整**：支持终端风格的编辑器背景壁纸、默认开启打字机模式、`⌘A` / `Ctrl+A` 一键全选全文。
- **完整品牌隔离**：遵循上游 `BRAND.md` 与 `AGPL-3.0-only` 协议，移除原版品牌图标与自动更新服务。

### 构建

```sh
go tool fetch
go run ./cmd/violet
```

---

## English

A personal fork of [**Incipit**](https://github.com/caelyreth/incipit) by [Yu (Caelyreth)](https://github.com/caelyreth).

### A Note of Thanks

First and foremost, all credit for the extraordinary writing experience belongs to **Incipit** and its original author. Incipit is a remarkable piece of craftsmanship — its native Go editor engine, typography, live Markdown/TeX/Typst shaping, CJK support, and motion design are a joy to write in.

**If you haven't tried the original [Incipit](https://github.com/caelyreth/incipit), please go try it first.** Its calm, thoughtful notebook & Field workflow is genuinely worth experiencing as originally designed.

### What Violet Changes

Violet exists only because I personally prefer organizing notes as plain folders and files on disk while keeping Incipit's editing feel intact:

- **Traditional folder workspace**: replaces Incipit's SQLite notebook, Sheets, Inbox, Tray, and Field with a collapsible folder sidebar, tabs, focus-aware split panes, and Quick Open (`⌘P`).
- **Pure Markdown storage**: reads and writes plain `.md` files directly on disk, storing pasted/inserted images in sibling `./<filename>_assets/` directories.
- **Personal preferences**: optional translucent editor background wallpaper, typewriter mode enabled by default, and single-press Select All (`⌘A` / `Ctrl+A`) for the whole document.
- **Full brand separation**: removes all upstream Incipit brand artwork and auto-update endpoints in full respect of upstream `BRAND.md` and `AGPL-3.0-only`.

### Build

```sh
go tool fetch
go run ./cmd/violet
```

---

## License

Licensed under **AGPL-3.0-only** ([LICENSE](LICENSE)), derived from [Incipit](https://github.com/caelyreth/incipit) (`Copyright © 2026 Yu (Caelyreth)`). Third-party notices are preserved in place.
