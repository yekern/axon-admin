package attachment

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/yekern/axon/filesystem"
	"github.com/yekern/axon/logger"

	"axon-admin/internal/services/sysconfig"
)

const (
	previewMaxSide = 1280
	maxImagePixels = int64(40_000_000)
)

// imageDimensions 读取图片宽高；非标准图片/不支持格式返回 0,0。
func imageDimensions(path string) (int, int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// generateVariants 为本机存储的 jpg/png 生成缩略图与预览图(只缩不放)。
// 返回存活的 thumb/preview 对象 key；失败时对应 key 为空并记录日志，不阻断上传。
func (s *Service) generateVariants(ctx context.Context, disk filesystem.Storage, tempPath, dir, md5hex, ext string, settings sysconfig.StorageSettings) (string, string) {
	if !settings.ImageEnabled || settings.ImageProcessor == "imgproxy" {
		return "", ""
	}
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return "", ""
	}
	f, err := os.Open(tempPath)
	if err != nil {
		return "", ""
	}
	cfg, _, cfgErr := image.DecodeConfig(f)
	if cfgErr != nil || int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		_ = f.Close()
		return "", ""
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		_ = f.Close()
		return "", ""
	}
	img, _, err := image.Decode(f)
	_ = f.Close()
	if err != nil {
		return "", ""
	}
	b := img.Bounds()
	m := b.Dx()
	if b.Dy() > m {
		m = b.Dy()
	}
	thumbMax := settings.ImageThumbMaxSide
	if thumbMax <= 0 {
		thumbMax = 320
	}
	thumbKey := s.putVariant(ctx, disk, img, m, thumbMax, dir, md5hex+"_thumb"+ext, ext, settings.ImageQualityLevel)
	previewKey := s.putVariant(ctx, disk, img, m, previewMaxSide, dir, md5hex+"_preview"+ext, ext, settings.ImageQualityLevel)
	return thumbKey, previewKey
}

func (s *Service) putVariant(ctx context.Context, disk filesystem.Storage, img image.Image, srcMax, maxSide int, dir, name, ext, qualityLevel string) string {
	if srcMax <= maxSide || disk == nil {
		return ""
	}
	data, err := resizeEncode(img, maxSide, ext, qualityLevel)
	if err != nil {
		return ""
	}
	key := dir + "/" + name
	if err := disk.Put(ctx, key, bytes.NewReader(data), int64(len(data))); err != nil {
		logger.WithContext(ctx).Warn("attachment: write image variant failed: " + err.Error())
		return ""
	}
	return key
}

func resizeEncode(img image.Image, maxSide int, ext, qualityLevel string) ([]byte, error) {
	b := img.Bounds()
	w, h := scaledSize(b.Dx(), b.Dy(), maxSide)
	if w <= 0 || h <= 0 {
		return nil, nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	var buf bytes.Buffer
	if ext == ".png" {
		if err := png.Encode(&buf, dst); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	q := jpegQuality(qualityLevel)
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: q}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func scaledSize(w, h, maxSide int) (int, int) {
	if w <= 0 || h <= 0 || maxSide <= 0 {
		return 0, 0
	}
	m := w
	if h > m {
		m = h
	}
	if m <= maxSide {
		return w, h
	}
	if w >= h {
		nh := h * maxSide / w
		if nh < 1 {
			nh = 1
		}
		return maxSide, nh
	}
	nw := w * maxSide / h
	if nw < 1 {
		nw = 1
	}
	return nw, maxSide
}

func jpegQuality(level string) int {
	switch level {
	case "high":
		return 90
	case "low":
		return 70
	default:
		return 80
	}
}
