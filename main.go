package main

import (
	"fmt"
	// "github.com/charmbracelet/huh"
)

type BackupSource struct {
	Name string
	Path string
}

type BackupDestination {
	Name string
	Path string
	Label string
}

func main() {
	fmt.Println("Hello, World!")
}
