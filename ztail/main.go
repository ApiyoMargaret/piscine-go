package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		return
	}

	var bytesToRead int
	fmt.Sscanf(os.Args[2], "%d", &bytesToRead)

	files := os.Args[3:]

	exitStatus := 0
	multipleFiles := len(files) > 1

	for i, filename := range files {
		if multipleFiles {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", filename)
		}

		file, err := os.Open(filename)
		if err != nil {
			fmt.Println(err)
			exitStatus = 1
			continue
		}

		stat, _ := file.Stat()
		fileSize := stat.Size()

		start := int(fileSize) - bytesToRead
		if start < 0 {
			start = 0
		}

		file.Seek(int64(start), 0)
		buffer := make([]byte, bytesToRead)
		n, _ := file.Read(buffer)

		if n > 0 {
			os.Stdout.Write(buffer[:n])
		}

		file.Close()
	}

	if exitStatus == 1 {
		os.Exit(1)
	}
}
