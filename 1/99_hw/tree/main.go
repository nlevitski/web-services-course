package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

func main() {
	out := new(bytes.Buffer)
	length := len(os.Args)
	if length < 2 || length > 3 {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := length == 3 && os.Args[2] == "-f"

	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}

func dirTree(out *bytes.Buffer, path string, printFiles bool) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	render(out, absPath, "", printFiles)
	fmt.Println(out.String())
	return nil
}
func render(out *bytes.Buffer, curPath string, depth string, printFiles bool) {
	sortedList, err := sortedListFromPath(curPath, printFiles)
	if err != nil {
		panic(err)
	}
	prefix := "├───"
	tabfix := "│\t"
	last := len(sortedList) - 1
	for i, dirEntry := range sortedList {
		if last == i {
			prefix = "└───"
			tabfix = "\t"
		}
		if dirEntry.IsDir() {
			joined := filepath.Join(curPath, dirEntry.Name())
			out.WriteString(depth + prefix + dirEntry.Name() + "\n")
			render(out, joined, depth+tabfix, printFiles)
		} else if printFiles {
			info, err := dirEntry.Info()
			if err != nil {
				panic(err)
			}
			fileInfo := dirEntry.Name() + " " + "(" + sizeValueString(&info) + ")"
			out.WriteString(depth + prefix + fileInfo + "\n")
		}
	}
}

func sortedListFromPath(currentPath string, printFiles bool) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir((currentPath))
	if err != nil {
		return nil, err
	}
	filteredEntries := make([]os.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Name() == ".DS_Store" {
			continue
		}
		if !printFiles && !entry.IsDir() {
			continue
		}
		filteredEntries = append(filteredEntries, entry)
	}
	return filteredEntries, nil
}

func sizeValueString(fileInfo *fs.FileInfo) string {
	value := (*fileInfo).Size()
	if value == 0 {
		return "empty"
	}
	return strconv.FormatInt(value, 10) + "b"
}
