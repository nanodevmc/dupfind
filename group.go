package main

import (
	"fmt"
	"sync"
)

type Group struct {
	paths []string
	size  int64
}

func findDuplicates(bySize map[int64][]string) (map[string][]string, error) {
	byHash := make(map[string][]string)

	done := 0
	for _, paths := range bySize {
		done++
		fmt.Printf("\rПроверено групп: %d из %d", done, len(bySize))
		if len(paths) < 2 {
			continue
		}

		for _, same := range hashGroup(paths, hashStart) {
			if len(same) < 2 {
				continue
			}

			for hash, full := range hashGroup(same, hashFile) {
				byHash[hash] = full
			}
		}
	}
	fmt.Println()
	return byHash, nil
}

func hashGroup(paths []string, hash func(string) (string, error)) map[string][]string {
	result := make(map[string][]string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 2)

	for _, path := range paths {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			h, err := hash(path)
			if err != nil {
				fmt.Println("ошибка:", err)
				return
			}

			mu.Lock()
			result[h] = append(result[h], path)
			mu.Unlock()
		}()
	}

	wg.Wait()
	return result
}
