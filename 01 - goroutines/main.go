// Step 01: Goroutines
// Problem: Main exits before goroutines finish

package main

import (
	"fmt"
	"time"
)

type File struct {
	Name string
	Size time.Duration
}

func download(file File) {
	fmt.Printf("Downloading %s...\n", file.Name)
	time.Sleep(file.Size)
	fmt.Printf("Downloaded %s!\n\n", file.Name)
}

func main() {
	files := []File{
		{"image.png", 2 * time.Second},
		{"video.mp4", 3 * time.Second},
		{"document.pdf", 1 * time.Second},
	}

	for _, file := range files {
		go download(file)
	}

	// Problem: program exits immediately!
	// Try removing Scanln to see
	fmt.Scanln()
}
