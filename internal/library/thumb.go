package library

import (
	"fmt"
	"image"
	_ "image/gif"  // 注册解码器
	_ "image/jpeg" // 注册解码器
	"image/png"
	"os"
	"path/filepath"

	_ "golang.org/x/image/bmp" // 注册解码器
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // 注册解码器

	"github.com/zhouzirui/dayline/internal/model"
)

// defaultThumbEdge 是缩略图的长边像素。
const defaultThumbEdge = 512

// maxThumbPixels 是解码原图的上限：一张 8000×8000 的图解码后要 256MB，
// 在视图里再放大只会把内存吃光。
const maxThumbPixels = 80_000_000

// Thumb 返回附件的缩略图路径，必要时生成并缓存。
//
// 缓存写在 `.cache/thumbs/<attachment-id>_<长边>.png`，可以随时删除；
// 生成是原子的：先写临时文件、fsync，再改名，不会留下半个文件。
// 原图缺失时返回包装了 os.ErrNotExist 的错误，调用方显示"文件缺失"。
func (l *Library) Thumb(a model.Attachment, maxEdge int) (string, error) {
	if !a.IsImage() {
		return "", fmt.Errorf("%w: %s", ErrNotImage, a.ID)
	}
	if maxEdge <= 0 {
		maxEdge = defaultThumbEdge
	}
	src, err := l.Resolve(a.RelPath)
	if err != nil {
		return "", err
	}
	// 原图先于缓存检查：缓存还在但原图被删掉时，界面必须显示「文件缺失」，
	// 不能拿一张永远不会更新的旧缩略图冒充。
	if _, err := os.Stat(src); err != nil {
		return "", fmt.Errorf("library: 读取图片 %s: %w", a.RelPath, err)
	}

	dst := filepath.Join(l.ThumbsDir(), fmt.Sprintf("%s_%d.png", a.ID, maxEdge))
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
		return dst, nil
	}

	cfg, err := decodeConfig(src)
	if err != nil {
		return "", fmt.Errorf("library: 读取图片 %s: %w", a.RelPath, err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return "", fmt.Errorf("library: %s 尺寸无效: %w", a.RelPath, model.ErrInvalid)
	}
	if cfg.Width*cfg.Height > maxThumbPixels {
		return "", fmt.Errorf("library: %s 太大（%d×%d），不做缩略图: %w",
			a.RelPath, cfg.Width, cfg.Height, model.ErrInvalid)
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return "", fmt.Errorf("library: 打开图片 %s: %w", a.RelPath, err)
	}
	img, _, err := image.Decode(srcFile)
	srcFile.Close()
	if err != nil {
		return "", fmt.Errorf("library: 解码 %s: %w", a.RelPath, err)
	}

	w, h := fitWithin(cfg.Width, cfg.Height, maxEdge)
	thumb := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(thumb, thumb.Bounds(), img, img.Bounds(), xdraw.Src, nil)

	if err := writePNGAtomic(dst, thumb); err != nil {
		return "", err
	}
	return dst, nil
}

func decodeConfig(path string) (image.Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return image.Config{}, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	return cfg, err
}

// fitWithin 按长边缩放，不放大。
func fitWithin(w, h, edge int) (int, int) {
	if w <= edge && h <= edge {
		return w, h
	}
	if w >= h {
		return edge, max(1, h*edge/w)
	}
	return max(1, w*edge/h), edge
}

func writePNGAtomic(path string, img image.Image) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".thumb-*")
	if err != nil {
		return fmt.Errorf("library: 创建缩略图临时文件: %w", err)
	}
	name := tmp.Name()
	cleanup := func() { os.Remove(name) }

	if err := png.Encode(tmp, img); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf("library: 编码缩略图: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf("library: fsync 缩略图: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("library: 关闭缩略图: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		cleanup()
		return fmt.Errorf("library: 写入缩略图 %s: %w", path, err)
	}
	return syncDir(filepath.Dir(path))
}
