package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/christopherfujino/backup_go/checksum"
	"github.com/christopherfujino/backup_go/manifest"
)

func main() {
	// TODO: validate CLI args
	if len(os.Args) != 2 {
		panic("Usage: backup_go [FILEPATH]")
	}
	var localPath = os.Args[1]
	file, err := os.Open(localPath)
	if err != nil {
		panic(err)
	}

	var sum = checksum.Hash(file)
	var m = manifest.Create(filepath.Base(localPath), sum)

	fmt.Printf("%s\n", m.Format())
}
