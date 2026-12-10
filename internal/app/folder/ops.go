package folder

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/markdown"
	"github.com/TOKAMAK9000/violet/locales"
)

var (
	ErrInvalidName = errors.New("folder: invalid name")
	ErrAlreadyExists = errors.New("folder: target already exists")
	ErrCycleMove   = errors.New("folder: cannot move a folder into itself")
)

// CreateFile creates a new empty Markdown file inside dir, appending .md if
// needed and auto-numbering if the name is blank or taken.
func CreateFile(dir, wanted string) (string, error) {
	name := sanitizeFileName(wanted)
	if name == "" {
		name = locales.Untitled()
	}
	if !IsMarkdownFile(name) {
		name += ".md"
	}
	path := uniquePath(dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// CreateFolder creates a new directory inside dir, auto-numbering if taken.
func CreateFolder(dir, wanted string) (string, error) {
	name := sanitizeFileName(wanted)
	if name == "" {
		name = locales.VioletNewFolder()
	}
	path := uniquePath(dir, name)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", err
	}
	return path, nil
}

// Rename renames a file or folder within its parent directory. When renaming a
// Markdown file that has a sibling `<old>_assets/` directory, the assets folder
// is renamed to `<new>_assets/` and relative references in the Markdown file are
// updated automatically.
func Rename(oldPath, newName string, self *SelfWrites) (string, error) {
	cleanName := sanitizeFileName(newName)
	if cleanName == "" {
		return "", ErrInvalidName
	}
	info, err := os.Stat(oldPath)
	if err != nil {
		return "", err
	}
	if !info.IsDir() && IsMarkdownFile(oldPath) && !IsMarkdownFile(cleanName) {
		cleanName += filepath.Ext(oldPath)
	}
	newPath := filepath.Join(filepath.Dir(oldPath), cleanName)
	if filepath.Clean(newPath) == filepath.Clean(oldPath) {
		return oldPath, nil
	}
	if _, err := os.Stat(newPath); err == nil {
		return "", ErrAlreadyExists
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}
	if !info.IsDir() && IsMarkdownFile(oldPath) {
		oldAssets := filepath.Join(filepath.Dir(oldPath), markdown.AssetsDirName(oldPath))
		newAssets := filepath.Join(filepath.Dir(newPath), markdown.AssetsDirName(newPath))
		if aInfo, err := os.Stat(oldAssets); err == nil && aInfo.IsDir() && oldAssets != newAssets {
			if _, dstErr := os.Stat(newAssets); errors.Is(dstErr, fs.ErrNotExist) {
				if err := os.Rename(oldAssets, newAssets); err == nil {
					rewriteAssetRefs(newPath, markdown.AssetsDirName(oldPath), markdown.AssetsDirName(newPath), self)
				}
			}
		}
	}
	return newPath, nil
}

// Move moves a file (with its sibling `_assets` folder if present) or directory
// into dstDir.
func Move(srcPath, dstDir string) (string, error) {
	srcClean := filepath.Clean(srcPath)
	dstClean := filepath.Clean(dstDir)
	if filepath.Dir(srcClean) == dstClean {
		return srcClean, nil
	}
	if srcClean == dstClean || strings.HasPrefix(dstClean+string(filepath.Separator), srcClean+string(filepath.Separator)) {
		return "", ErrCycleMove
	}
	info, err := os.Stat(srcClean)
	if err != nil {
		return "", err
	}
	dstPath := uniquePath(dstClean, filepath.Base(srcClean))
	if err := os.Rename(srcClean, dstPath); err != nil {
		return "", err
	}
	if !info.IsDir() && IsMarkdownFile(srcClean) {
		oldAssets := filepath.Join(filepath.Dir(srcClean), markdown.AssetsDirName(srcClean))
		newAssets := filepath.Join(dstClean, markdown.AssetsDirName(dstPath))
		if aInfo, err := os.Stat(oldAssets); err == nil && aInfo.IsDir() {
			if _, dstErr := os.Stat(newAssets); errors.Is(dstErr, fs.ErrNotExist) {
				_ = os.Rename(oldAssets, newAssets)
			}
		}
	}
	return dstPath, nil
}

// UndoTrash records a reversible move to Trash so the user can undo deletion
// immediately without a confirmation dialog.
type UndoTrash struct {
	Original       string
	Trashed        string
	AssetsOriginal string
	AssetsTrashed  string
	IsDir          bool
}

// Trash moves path (and any sibling `_assets/` directory for Markdown files) to
// the OS Trash (~/.Trash on macOS) or fallback trashDir, returning an UndoTrash
// handle for one-click restore.
func Trash(path, fallbackTrashDir string) (UndoTrash, error) {
	info, err := os.Stat(path)
	if err != nil {
		return UndoTrash{}, err
	}
	trashDir := resolveTrashDir(fallbackTrashDir)
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		return UndoTrash{}, err
	}
	base := filepath.Base(path)
	trashed := uniqueTrashPath(trashDir, base)
	if err := os.Rename(path, trashed); err != nil {
		return UndoTrash{}, err
	}
	undo := UndoTrash{
		Original: path,
		Trashed:  trashed,
		IsDir:    info.IsDir(),
	}
	if !info.IsDir() && IsMarkdownFile(path) {
		assetsOrig := filepath.Join(filepath.Dir(path), markdown.AssetsDirName(path))
		if aInfo, err := os.Stat(assetsOrig); err == nil && aInfo.IsDir() {
			assetsTrashed := uniqueTrashPath(trashDir, filepath.Base(assetsOrig))
			if err := os.Rename(assetsOrig, assetsTrashed); err == nil {
				undo.AssetsOriginal = assetsOrig
				undo.AssetsTrashed = assetsTrashed
			}
		}
	}
	return undo, nil
}

// RestoreTrash moves a previously trashed item (and its assets folder) back to
// its original path.
func RestoreTrash(u UndoTrash) error {
	if u.Trashed == "" || u.Original == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(u.Original), 0o755); err != nil {
		return err
	}
	if err := os.Rename(u.Trashed, u.Original); err != nil {
		return err
	}
	if u.AssetsTrashed != "" && u.AssetsOriginal != "" {
		_ = os.Rename(u.AssetsTrashed, u.AssetsOriginal)
	}
	return nil
}

func resolveTrashDir(fallback string) string {
	if runtime.GOOS == "darwin" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, ".Trash")
		}
	}
	if fallback != "" {
		return fallback
	}
	return filepath.Join(os.TempDir(), "violet-trash")
}

func uniquePath(dir, name string) string {
	candidate := filepath.Join(dir, name)
	if _, err := os.Stat(candidate); errors.Is(err, fs.ErrNotExist) {
		return candidate
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		next := filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, i, ext))
		if _, err := os.Stat(next); errors.Is(err, fs.ErrNotExist) {
			return next
		}
	}
}

func uniqueTrashPath(trashDir, name string) string {
	candidate := filepath.Join(trashDir, name)
	if _, err := os.Stat(candidate); errors.Is(err, fs.ErrNotExist) {
		return candidate
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	stamp := time.Now().Format("150405")
	for i := 1; ; i++ {
		suffix := stamp
		if i > 1 {
			suffix = fmt.Sprintf("%s-%d", stamp, i)
		}
		next := filepath.Join(trashDir, fmt.Sprintf("%s %s%s", stem, suffix, ext))
		if _, err := os.Stat(next); errors.Is(err, fs.ErrNotExist) {
			return next
		}
	}
}

func rewriteAssetRefs(mdPath, oldDirName, newDirName string, self *SelfWrites) {
	raw, err := os.ReadFile(mdPath)
	if err != nil {
		return
	}
	text := string(raw)
	repl := strings.NewReplacer(
		"(./"+oldDirName+"/", "(./"+newDirName+"/",
		"(<./"+oldDirName+"/", "(<./"+newDirName+"/",
		"("+oldDirName+"/", "("+newDirName+"/",
		"(<"+oldDirName+"/", "(<"+newDirName+"/",
	)
	updated := repl.Replace(text)
	if updated != text {
		_ = WriteMarkdownAtomic(mdPath, updated, self)
	}
}
