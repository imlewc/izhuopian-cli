package skills

import (
	"embed"
	"io/fs"
	"path"
	"strings"
)

//go:embed izhuopian/SKILL.md izhuopian/references/*.md
var embedded embed.FS

// FS returns the embedded skill filesystem rooted at skills/izhuopian.
func FS() fs.FS {
	sub, err := fs.Sub(embedded, "izhuopian")
	if err != nil {
		panic("embedded izhuopian skill missing: " + err.Error())
	}
	return sub
}

// Read returns the raw bytes of a file relative to skills/izhuopian (defaults to SKILL.md).
func Read(relPath string) ([]byte, error) {
	cleaned := strings.TrimSpace(relPath)
	if cleaned == "" {
		cleaned = "SKILL.md"
	}
	cleaned = strings.TrimPrefix(path.Clean("/"+cleaned), "/")
	return fs.ReadFile(FS(), cleaned)
}

// List returns all embedded relative file paths under skills/izhuopian.
func List() ([]string, error) {
	var files []string
	err := fs.WalkDir(FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}
