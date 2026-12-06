package components

import "github.com/ekesti/etch/ui"

// MenuPresentation selects between OS-native menus (macOS) and Incipit's
// raised hairline flyout menus.
type MenuPresentation uint8

const (
	SystemMenus MenuPresentation = iota
	FlyoutMenus
)

// menuPresentation keeps the system's menus on macOS unless overridden.
var menuPresentation = SystemMenus
var menuOverMaterialValue = float32(0.85)

var menuStyleKey = ui.NewContext(menuStyleConfig{presentation: SystemMenus})
