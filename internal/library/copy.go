package library

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// DirState 是目标文件夹的三种状态。
type DirState int

const (
	// DirEmpty 是空文件夹（只有 .DS_Store 也算空）。
	DirEmpty DirState = iota
	// DirLibrary 是已有 Dayline 库的文件夹。
	DirLibrary
	// DirUnknown 有 Dayline 不认识的文件。
	DirUnknown
)

// InspectDir 判断目标文件夹是否可以接收复制或直接打开。
func InspectDir(dir string) (DirState, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return DirUnknown, fmt.Errorf("library: 读取 %s: %w", dir, err)
	}
	hasDB := false
	other := false
	for _, e := range entries {
		name := e.Name()
		if name == "dayline.db" {
			hasDB = true
			continue
		}
		if name == ".DS_Store" || strings.HasPrefix(name, ".") {
			continue
		}
		other = true
	}
	switch {
	case hasDB:
		return DirLibrary, nil
	case other:
		return DirUnknown, nil
	}
	return DirEmpty, nil
}

// UnsafeLocation 判断路径是否位于 iCloud、已知云同步目录或非本地磁盘挂载点。
func UnsafeLocation(dir string) bool {
	p := filepath.ToSlash(dir)
	if strings.Contains(p, "Mobile Documents") || strings.Contains(p, "CloudStorage") {
		return true
	}
	return isRemoteMount(dir)
}

// CopyLibrary 把 src 根目录下的数据库与附件复制进 dst；dst 必须为空。
//
// 跳过 `.cache`。进度按字节报告；ctx 取消或任何失败都会删掉这次复制
// 产生的文件，目标目录本身不删。
func CopyLibrary(ctx context.Context, src, dst string, progress func(copied, total int64)) error {
	files, total, err := libraryFiles(src)
	if err != nil {
		return err
	}
	var copied int64
	created := make([]string, 0, len(files))
	for _, rel := range files {
		if err := ctx.Err(); err != nil {
			cleanupCopy(dst, created)
			return err
		}
		from := filepath.Join(src, rel)
		to := filepath.Join(dst, rel)
		n, err := copyFileSync(from, to)
		if err != nil {
			cleanupCopy(dst, created)
			return err
		}
		created = append(created, rel)
		copied += n
		if progress != nil {
			progress(copied, total)
		}
	}
	return nil
}

func libraryFiles(root string) ([]string, int64, error) {
	var files []string
	var total int64
	add := func(rel string, size int64) {
		files = append(files, rel)
		total += size
	}
	for _, name := range []string{"dayline.db", "dayline.db-wal"} {
		st, err := os.Stat(filepath.Join(root, name))
		if err == nil {
			add(name, st.Size())
		} else if !os.IsNotExist(err) {
			return nil, 0, fmt.Errorf("library: 读取 %s: %w", name, err)
		}
	}
	att := filepath.Join(root, "attachments")
	err := filepath.WalkDir(att, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		add(rel, info.Size())
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, 0, fmt.Errorf("library: 列出附件: %w", err)
	}
	return files, total, nil
}

func cleanupCopy(dst string, rels []string) {
	for _, rel := range rels {
		os.Remove(filepath.Join(dst, rel))
	}
}

// copyFileSync 复制单个文件并 fsync，作为复制库的底层。
func copyFileSync(src, dst string) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, fmt.Errorf("library: 创建 %s: %w", filepath.Dir(dst), err)
	}
	in, err := os.Open(src)
	if err != nil {
		return 0, fmt.Errorf("library: 打开 %s: %w", src, err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return 0, fmt.Errorf("library: 创建 %s: %w", dst, err)
	}
	n, err := io.Copy(out, in)
	if err != nil {
		out.Close()
		return n, fmt.Errorf("library: 复制 %s: %w", src, err)
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return n, fmt.Errorf("library: fsync %s: %w", dst, err)
	}
	if err := out.Close(); err != nil {
		return n, fmt.Errorf("library: 关闭 %s: %w", dst, err)
	}
	return n, nil
}

// RemoveCopy 删掉 CopyLibrary 写进目标目录的数据库与附件，保留目录本身。
func RemoveCopy(dst string) {
	for _, name := range []string{"dayline.db", "dayline.db-wal"} {
		os.Remove(filepath.Join(dst, name))
	}
	os.RemoveAll(filepath.Join(dst, "attachments"))
}
