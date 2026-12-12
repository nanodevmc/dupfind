package main

import (
	"fmt"
	"os"
)
func main() {
	if len(os.Args) < 2{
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

	for _, paths := range dups {
		if len(paths) > 1 {
			fmt.Println("Дубликаты:", paths)
			found = true
		}
	} // цикл закончился здесь

	if !found {
		fmt.Println("Дубликаты отсутствуют")
	}
}