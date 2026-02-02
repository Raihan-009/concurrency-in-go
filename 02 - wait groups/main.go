// Step 02: WaitGroups
// Solution: Wait for all downloads to complete

package main

import (
	"fmt"
	"sync"
	"time"
)

type File struct {
	Name string
	Size time.Duration
}

func download(file File) {
	fmt.Printf("Downloading %s...\n", file.Name)
	time.Sleep(file.Size)
	fmt.Printf("Downloaded %s!\n", file.Name)
}

func main() {
	files := []File{
		{"image.png", 2 * time.Second},
		{"video.mp4", 3 * time.Second},
		{"document.pdf", 1 * time.Second},
	}

	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)

		go func() {
			defer wg.Done()
			download(file)
		}()
	}

	wg.Wait()
	fmt.Println("\nAll downloads complete!")
}
