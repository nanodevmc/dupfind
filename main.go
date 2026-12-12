package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("использование: dupfind <папка>")
		return
	}

	root := os.Args[1]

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
	found := false

	dups, err := findDuplicates(files)
	if err != nil {
		fmt.Println("ошибка:", err)
		return
	}
	var wasted int64

	for _, paths := range dups {
		if len(paths) > 1 {
			info, err := os.Stat(paths[0])
			if err != nil {
				fmt.Println("ошибка:", err)
				return
			}
			wasted += info.Size() * int64(len(paths)-1)
			found = true
			fmt.Println("Дубликаты:", paths, "Размер каждого", formatSize(info.Size()))
		}
	} // цикл закончился здесь
	if !found {
		fmt.Println("Дубликаты отсутствуют")
	} else {
		fmt.Println("Размер удаляемых файлов:", formatSize(wasted))
	}
}
