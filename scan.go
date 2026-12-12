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
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}

		// fmt.Println("Папка:", path, "размер:", info.Size())
		result[info.Size()] = append(result[info.Size()], path)
		// 3 вещи
		// (map[int64][]string, error)
		return nil
	})

	return result, err
}
