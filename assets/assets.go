// Package assets holds the brand artwork Violet embeds in the binary.
package assets

import _ "embed"

// Profile is the monochrome vector fallback mark.
//
//go:embed violet.icon/Assets/violet.svg
var Profile []byte

// IconPNG is the engraved Violet medallion application icon (1024x1024 PNG).
//
//go:embed icon.png
var IconPNG []byte
