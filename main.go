package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"time"
)

func main() {
	version := "v0.1.0"
	if len(os.Args) < 2 {
		fmt.Println("использование: dupfind <папка>")
		fmt.Println(version)
		return
	}

	root := os.Args[1]
	start := time.Now()

	files, err := scan(root)
	if err != nil {
		fmt.Println("ошибка:", err)
		return
	}

	count := 0
	for _, paths := range files {
		count += len(paths)
	}
	fmt.Println("Проверено файлов:", count)

	dups, err := findDuplicates(files)
	if err != nil {
		fmt.Println("ошибка:", err)
		return
	}

	var wasted int64
	var groups []Group
	found := false

	for _, paths := range dups {
		if len(paths) > 1 {
			info, err := os.Stat(paths[0])
			if err != nil {
				fmt.Println("ошибка:", err)
				return
			}
			wasted += info.Size() * int64(len(paths)-1)
			found = true
			groups = append(groups, Group{paths: paths, size: info.Size()})
		}
	}

	slices.SortFunc(groups, func(a, b Group) int {
		return cmp.Compare(b.size, a.size)
	})

	for _, g := range groups {
		fmt.Println(formatSize(g.size), "×", len(g.paths))

		for _, path := range g.paths {
			fmt.Println("   ", path)
		}

		// fmt.Println("Дубликаты:", g.paths, "Размер каждого", formatSize(g.size))
	}

	if !found {
		fmt.Println("Дубликаты отсутствуют")
	} else {
		fmt.Println("Можно освободить:", formatSize(wasted))
	}
	fmt.Println("Время:", time.Since(start))
}
