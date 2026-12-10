package folder

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher observes a workspace root recursively for external file/folder
// changes, debouncing bursts and ignoring hidden dotfiles/temp saves.
type Watcher struct {
	root string
	w    *fsnotify.Watcher

	mu     sync.Mutex
	closed bool
	done   chan struct{}
}

// WatchCallbacks receives debounced workspace notifications on a background
// goroutine; callers should marshal UI updates onto the main thread.
type WatchCallbacks struct {
	OnTreeChanged func()
	OnFileChanged func(path string)
}

// Watch starts watching root recursively.
func Watch(root string, cb WatchCallbacks) (*Watcher, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	wt := &Watcher{
		root: absRoot,
		w:    fw,
		done: make(chan struct{}),
	}
	_ = wt.addTree(absRoot)
	go wt.loop(cb)
	return wt, nil
}

// Close stops watching and waits for the loop to exit.
func (w *Watcher) Close() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return nil
	}
	w.closed = true
	w.mu.Unlock()
	err := w.w.Close()
	<-w.done
	return err
}

func (w *Watcher) addTree(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if path != w.root && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		_ = w.w.Add(path)
		return nil
	})
}

func (w *Watcher) loop(cb WatchCallbacks) {
	defer close(w.done)
	const debounce = 120 * time.Millisecond
	var timer *time.Timer
	var timerC <-chan time.Time
	treeDirty := false
	modified := map[string]bool{}

	flush := func() {
		if treeDirty && cb.OnTreeChanged != nil {
			cb.OnTreeChanged()
		}
		if cb.OnFileChanged != nil {
			for p := range modified {
				cb.OnFileChanged(p)
			}
		}
		treeDirty = false
		clear(modified)
	}

	reset := func() {
		if timer == nil {
			timer = time.NewTimer(debounce)
			timerC = timer.C
			return
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(debounce)
	}

	for {
		select {
		case ev, ok := <-w.w.Events:
			if !ok {
				if timer != nil {
					timer.Stop()
				}
				return
			}
			base := filepath.Base(ev.Name)
			if strings.HasPrefix(base, ".") {
				continue
			}
			if ev.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
				treeDirty = true
				if ev.Op&fsnotify.Create != 0 {
					if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
						_ = w.addTree(ev.Name)
					}
				}
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create) != 0 && IsMarkdownFile(base) {
				modified[filepath.Clean(ev.Name)] = true
			}
			if treeDirty || len(modified) > 0 {
				reset()
			}
		case _, ok := <-w.w.Errors:
			if !ok {
				return
			}
		case <-timerC:
			timerC = nil
			timer = nil
			flush()
		}
	}
}
