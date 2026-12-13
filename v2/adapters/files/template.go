package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

// ReadTemplate reads a trusted local source tree that must not change during the read.
func ReadTemplate(dir string) ([]appsrules.TemplateFile, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	tree := root.FS()
	source, err := listTemplate(tree)
	if err != nil {
		return nil, err
	}
	left := appsrules.MaxTemplateBytes
	for i, file := range source {
		body, err := readTemplateFile(tree, file.Path, left)
		if err != nil {
			return nil, err
		}
		source[i].Data = body
		left -= len(body)
	}
	return source, nil
}

func listTemplate(tree fs.FS) ([]appsrules.TemplateFile, error) {
	var source []appsrules.TemplateFile
	entries := 0
	err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		entries++
		if entries > appsrules.MaxTemplateEntries {
			return fmt.Errorf("template source exceeds entry limit")
		}
		if err := appsrules.ValidateTemplatePath(path); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("source entry %q is not a regular file", path)
		}
		source = append(source, appsrules.TemplateFile{Path: path, Executable: info.Mode()&0o111 != 0})
		return nil
	})
	return source, err
}

func readTemplateFile(tree fs.FS, path string, limit int) ([]byte, error) {
	file, err := tree.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if len(body) > limit {
		return nil, fmt.Errorf("template source exceeds byte limit at %q", path)
	}
	return body, err
}

// ErrTemplateDestinationExists is a refusal to use an existing template output directory.
var ErrTemplateDestinationExists = errors.New("template destination already exists")

// WriteTemplate creates a new output directory and exclusively creates every rendered file inside it.
func WriteTemplate(dir string, rendered []appsrules.TemplateFile) error {
	if err := os.Mkdir(dir, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return ErrTemplateDestinationExists
		}
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, file := range rendered {
		if err := writeTemplateFile(root, file); err != nil {
			return err
		}
	}
	return nil
}

func writeTemplateFile(root *os.Root, file appsrules.TemplateFile) error {
	if err := appsrules.ValidateTemplatePath(file.Path); err != nil {
		return err
	}
	path := filepath.FromSlash(file.Path)
	if err := root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	mode := fs.FileMode(0o644)
	if file.Executable {
		mode = 0o755
	}
	output, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, writeErr := output.Write(file.Data)
	return errors.Join(writeErr, output.Close())
}
