package main

import (
	"encoding/json"
	"fmt"
	"github.com/GoreeCloud/projects/internal/preview"
	"os"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "help") {
		fmt.Println("gc-projects preview list | version\nSynthetic fixture only; no Plane access.")
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("0.1.0-dev (source preview)")
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "preview" && os.Args[2] == "list" {
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		if err := e.Encode(preview.New().List()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "Usage: gc-projects preview list | version | help; live operations unavailable")
	os.Exit(2)
}
