package violet

import (
	"os"
	"sync"
	"time"

	"github.com/TOKAMAK9000/violet/internal/ui/components"
	"github.com/TOKAMAK9000/violet/internal/ui/motion"
	"github.com/TOKAMAK9000/violet/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// wallpaperState decodes and paints the user's terminal-style editor background
// image off the UI thread with smooth fade transitions and cover cropping.
type wallpaperState struct {
	mu      sync.Mutex
	path    string
	bitmap  *ui.Bitmap
	gen     uint64
	loading bool

	fade    motion.Fade
	painted bool
}

// setPath starts decoding path asynchronously if it changed.
func (w *wallpaperState) setPath(path string, wake func()) {
	w.mu.Lock()
	if w.path == path {
		w.mu.Unlock()
		return
	}
	w.path = path
	w.gen++
	gen := w.gen
	if path == "" {
		w.bitmap = nil
		w.loading = false
		w.mu.Unlock()
		if wake != nil {
			wake()
		}
		return
	}
	w.loading = true
	w.mu.Unlock()

	go func() {
		data, err := os.ReadFile(path)
		var bmp *ui.Bitmap
		if err == nil {
			bmp, _ = ui.DecodeBitmap(data)
		}
		w.mu.Lock()
		if w.gen == gen {
			w.bitmap = bmp
			w.loading = false
		}
		w.mu.Unlock()
		if wake != nil {
			wake()
		}
	}()
}

// active reports whether a decoded wallpaper bitmap is ready to draw.
func (w *wallpaperState) active() (*ui.Bitmap, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.bitmap, w.bitmap != nil
}

// paint draws the wallpaper cover-fitted into box over the page's base surface,
// modulated by opacity so prose contrast remains crisp in both dark and light themes.
func (w *wallpaperState) paint(p *ui.Painter, box ui.Rect, semantic theme.Theme, opacity float32, animate bool, now time.Time) bool {
	p.Fill(box, semantic.Surface.Page, 0)
	bmp, ok := w.active()
	alpha := w.fade.Step(ok && opacity > 0.001, now, animate && w.painted)
	w.painted = true
	if !ok || alpha <= 0.001 || box.W <= 0 || box.H <= 0 {
		return w.fade.Moving()
	}
	iw, ih := bmp.Size()
	bw, bh := float32(iw), float32(ih)
	if bw <= 0 || bh <= 0 {
		return w.fade.Moving()
	}
	// Aspect-fill (cover) center crop in bitmap pixel coordinates.
	boxAspect := box.W / box.H
	imgAspect := bw / bh
	src := ui.Rect{X: 0, Y: 0, W: bw, H: bh}
	if imgAspect > boxAspect {
		cropW := bh * boxAspect
		src.X = (bw - cropW) / 2
		src.W = cropW
	} else {
		cropH := bw / boxAspect
		src.Y = (bh - cropH) / 2
		src.H = cropH
	}
	eff := max(0, min(opacity, 0.9)) * alpha
	p.ImageRegion(bmp, src, box, ui.ImageOptions{
		Tint: ui.Color{R: 255, G: 255, B: 255, A: 255}.Alpha(eff),
	})
	// Subtle theme-colored atmospheric veil at the top edge so window chrome reads cleanly.
	topH := min(float32(72), box.H*0.2)
	if topH > 0 {
		p.FillGradient(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: topH}, ui.LinearGradient{
			From:  semantic.Surface.Page.Alpha(0.55 * alpha),
			To:    semantic.Surface.Page.Alpha(0),
			Angle: 180,
		}, 0)
	}
	_ = components.Rim
	return w.fade.Moving()
}
