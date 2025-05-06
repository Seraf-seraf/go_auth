package utils

import (
	"log"
	"os"
	"path/filepath"
)

func GetPathFromProjectRoot(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}

	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	for {
		if _, err = os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir + "/" + path, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			log.Fatal(os.ErrNotExist)
		}
		dir = parent
	}
}
