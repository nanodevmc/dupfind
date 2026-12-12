package main

import (
	"io/fs"
	"path/filepath"
)

func scan(root string) (map[int64][]string, error) {
	result := make(map[int64][]string)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}

		result[info.Size()] = append(result[info.Size()], path)
		return nil
	})

	return result, err
}
