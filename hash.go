package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func findDuplicates(bySize map[int64][]string) (map[string][]string, error) {
	byHash := make(map[string][]string)

	for _, paths := range bySize {
		if len(paths) < 2 {
			continue
		}

		for _, path := range paths {
			h1, err := hashFile(path)
			if err != nil {
				return nil, err
			}
			byHash[h1] = append(byHash[h1], path)
		}
	}

	return byHash, nil
}
