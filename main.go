package main

import (
	"BookMaster/bookMaster"
	"BookMaster/common"
	"BookMaster/directory"
	"BookMaster/fb2"
	zipArchive "archive/zip"
	"fmt"
	"github.com/nguyenthenguyen/docx"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func printFilename(info directory.FileInfo) {
	fmt.Printf("%s\n", info.Path)
}

func ProcessFB2(path string, info os.FileInfo) error {

	if fb2.IsFB2(path) {
		fb, err := fb2.Open(path)
		if err != nil {
			//fmt.Println(err)
			return err
		}

		return bookMaster.Process(path, fb)
	}
	return nil
}

func ProcessZip(path string, info os.FileInfo) error {
	r, err := zipArchive.OpenReader(path)
	if err != nil {
		// handle error
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if !fb2.IsFB2(f.Name) {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		// Read the file's content
		content, err := io.ReadAll(rc)
		if err != nil {
			return err
		}
		fb, err := fb2.ReadFromBytes(path, content)
		if err != nil {
			return err
		}
		return bookMaster.Process(path, fb)
	}
	return nil
}

func ProcessDocument(path string, info os.FileInfo) error {
	r, err := docx.ReadDocxFile(path)
	if err != nil {
		return err
	}
	defer r.Close()
	docx := r.Editable()
	paragraphs := docx.GetContent()
	for _, p := range paragraphs {
		fmt.Println(p)
	}
	return nil
}

func processFile(info directory.FileInfo) {
	//printFilename(info)
	var err error

	if fb2.IsFB2(info.Path) {
		err = ProcessFB2(info.Path, info.Info)
	} else if filepath.Ext(info.Path) == ".zip" {
		err = ProcessZip(info.Path, info.Info)
	} else if filepath.Ext(info.Path) == ".docx" {
		err = ProcessDocument(info.Path, info.Info)
	}

	if err != nil {
		log.Printf("Failed to process %s. Error %s\n", info.Path, err.Error())
		return
	}

	//common.RemoveFile(info.Path)
	common.RemoveFileAndDirIfEmpty(info.Path)
}

func findNonCopy(info directory.FileInfo) {
	if !strings.Contains(info.Path, "_copy_") {
		processFile(info)
	} else {
		os.Remove(info.Path)
	}
}

func SwapDirectoryNameParts(info directory.FileInfo) {
	dir := filepath.Dir(info.Path)
	name := filepath.Base(info.Path)
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '.' })

	if len(parts) != 2 {
		return
	}

	newPath := filepath.Join(dir, strings.Title(parts[1])+"."+strings.Title(parts[0]))
	err := os.Rename(info.Path, newPath)
	if err != nil {
		log.Printf("Failed to swap directory name parts for %s. Error %s\n", info.Path, err.Error())
	}
}

var extensions = []string{".fb2", ".zip"}

func main() {

	dir := &directory.Directory{Workers: 10}
	//err := dir.ProcessFilesRec("e:/Archive/Test", extensions, processFile)
	//err := dir.ProcessFilesRec("e:/Archive/Test", extensions, findNonCopy)
	//err := dir.ProcessFilesRec("E:\\Temp\\Process\\", extensions, processFile)
	err := dir.ProcessDirectoriesNonRec("E:\\Temp\\Process\\", SwapDirectoryNameParts)

	if err != nil {
		fmt.Println(err)
	}
}
