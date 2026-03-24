package main

import (
	"io"
	"os"
)

func main() {
	if len(os.Args) == 1 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	exitStatus := 0

	for i := 1; i < len(os.Args); i++ {
		filename := os.Args[i]

		file, err := os.Open(filename)
		if err != nil {
			os.Stderr.WriteString("ERROR: open " + filename + ": " + err.Error() + "\n")
			exitStatus = 1
			continue
		}

		io.Copy(os.Stdout, file)
		file.Close()
	}

	if exitStatus == 1 {
		os.Exit(1)
	}
}
