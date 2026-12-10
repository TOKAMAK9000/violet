package folder

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "image/gif"
	_ "image/jpeg"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/TOKAMAK9000/violet/internal/app/markdown"
	"github.com/TOKAMAK9000/violet/internal/app/storage"
	"github.com/TOKAMAK9000/violet/internal/editor/profile"
)

var (
	ErrUnsupportedImage = errors.New("folder: unsupported image format")
	ErrImageTooLarge    = errors.New("folder: image is too large")
)

const (
	maxImageBytes  = 64 << 20
	maxImagePixels = 64 << 20
)

// SaveAsset saves an image into mdPath's sibling ./<filename>_assets/ folder
// and returns a profile.Picture whose Media field is the relative Markdown path
// (e.g. "./chapter1_assets/image.png").
func SaveAsset(mdPath string, data []byte, origName string) (profile.Picture, error) {
	if len(data) > maxImageBytes {
		return profile.Picture{}, ErrImageTooLarge
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return profile.Picture{}, ErrUnsupportedImage
	}
	if cfg.Width*cfg.Height > maxImagePixels {
		return profile.Picture{}, ErrImageTooLarge
	}
	kind, ok := storage.MediaDecoderFormat(format)
	if !ok {
		return profile.Picture{}, ErrUnsupportedImage
	}
	if kind.NormalizePNG {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return profile.Picture{}, ErrUnsupportedImage
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return profile.Picture{}, err
		}
		data = buf.Bytes()
		origName = strings.TrimSuffix(origName, filepath.Ext(origName))
		if origName != "" {
			origName += "." + kind.StoredExtension
		}
	}

	assetsDir := filepath.Join(filepath.Dir(mdPath), markdown.AssetsDirName(mdPath))
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return profile.Picture{}, err
	}

	fileName := pickAssetFileName(assetsDir, origName, kind.StoredExtension, data)
	dst := filepath.Join(assetsDir, fileName)
	if _, err := os.Stat(dst); err != nil {
		if err := writeBytesAtomic(dst, data); err != nil {
			return profile.Picture{}, err
		}
	}

	ref := markdown.RelativeAssetRef(mdPath, fileName)
	return profile.Picture{
		Media:  ref,
		Width:  cfg.Width,
		Height: cfg.Height,
	}, nil
}

// ResolveAsset resolves a Markdown image reference relative to mdPath's folder.
// Remote URLs (http/https/data) return ok=false so nothing is fetched over the network.
func ResolveAsset(mdPath, ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", false
	}
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:") {
		return "", false
	}
	if strings.HasPrefix(lower, "file://") {
		u, err := url.Parse(ref)
		if err != nil || (u.Host != "" && u.Host != "localhost") || u.Path == "" {
			return "", false
		}
		return filepath.FromSlash(u.Path), true
	}
	if strings.HasPrefix(ref, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		return filepath.Join(home, ref[2:]), true
	}
	decoded, err := url.PathUnescape(ref)
	if err == nil && decoded != "" {
		ref = decoded
	}
	if filepath.IsAbs(ref) {
		return filepath.Clean(ref), true
	}
	return filepath.Clean(filepath.Join(filepath.Dir(mdPath), filepath.FromSlash(ref))), true
}

// DecodeImageDimensions reads pixel dimensions from a local image file.
func DecodeImageDimensions(absPath string) (int, int, bool) {
	f, err := os.Open(absPath)
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

// MarkdownOptions returns markdown.Options that resolve local image references
// relative to mdPath while preserving the exact reference string in Figure.Media.
func MarkdownOptions(mdPath string) markdown.Options {
	return markdown.Options{
		PreserveSyntax: true,
		Picture: func(source string) (profile.Picture, bool) {
			abs, ok := ResolveAsset(mdPath, source)
			if !ok {
				return profile.Picture{}, false
			}
			w, h, ok := DecodeImageDimensions(abs)
			if !ok {
				return profile.Picture{}, false
			}
			return profile.Picture{Media: source, Width: w, Height: h}, true
		},
	}
}

func pickAssetFileName(assetsDir, origName, ext string, data []byte) string {
	base := sanitizeFileName(filepath.Base(origName))
	if base == "" || base == "." || base == ".." {
		sum := sha256.Sum256(data)
		base = fmt.Sprintf("image-%s-%s.%s", time.Now().Format("20060102-150405"), hex.EncodeToString(sum[:4]), ext)
	} else if filepath.Ext(base) == "" {
		base += "." + ext
	}
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	fileExt := filepath.Ext(base)
	wantSum := sha256.Sum256(data)

	candidate := base
	for i := 2; ; i++ {
		existing, err := os.ReadFile(filepath.Join(assetsDir, candidate))
		if err != nil {
			return candidate
		}
		if sha256.Sum256(existing) == wantSum {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d%s", stem, i, fileExt)
	}
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	repl := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "\x00", "")
	return strings.TrimSpace(repl.Replace(name))
}

func writeBytesAtomic(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".violet-asset-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}
