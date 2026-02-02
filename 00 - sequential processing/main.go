// Step 00: Sequential Processing
// Problem: Downloading files one by one - very slow!

package main

import (
	"fmt"
	"time"
)

type File struct {
	Name string
	Size time.Duration // simulates download time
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
		download(file)
	}
}