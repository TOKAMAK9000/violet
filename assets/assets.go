// Package assets holds the brand artwork Violet draws itself: the
// emblem of the application icon (violet.icon), as its vector.
package assets

import _ "embed"

// Profile is the icon's vector mark, an SVG of filled paths.
//
//go:embed violet.icon/Assets/violet.svg
var Profile []byte
