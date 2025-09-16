package directory

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type FileInfo struct {
	Path string
	Info os.FileInfo
}

type task struct {
	info      FileInfo
	processor FileProcessor
}

type FileProcessor func(info FileInfo)

type Directory struct {
	Workers int
	tasks   chan task
	done    chan bool
	wg      sync.WaitGroup
}

func (dir *Directory) startWorker(done chan bool) {
	defer dir.wg.Done()
	for {
		select {
		case task := <-dir.tasks:

			task.processor(task.info)
		case <-dir.done:
			return
		}
	}

}

func (dir *Directory) startWorkers() error {
	if dir.tasks != nil {
		return errors.New("Directory already started")
	}

	dir.done = make(chan bool)

	if dir.tasks == nil {
		if dir.Workers < 0 {
			return errors.New("Invalid number of workers")
		}

		dir.wg.Add(dir.Workers)
		dir.tasks = make(chan task, dir.Workers)

		for i := 0; i < dir.Workers; i++ {
			go dir.startWorker(dir.done)
		}
	}

	return nil
}

func (dir *Directory) stopWorkers() {
	for i := 0; i < dir.Workers; i++ {
		dir.done <- true
	}
	dir.wg.Wait()
}

func (dir *Directory) ProcessDirectoriesNonRec(root string, processor FileProcessor) error {
	err := dir.startWorkers()
	if err != nil {
		return err
	}

	files, err := os.ReadDir(root)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if file.IsDir() {
			info, err := file.Info()
			if err != nil {
				break
			}
			dir.tasks <- task{FileInfo{filepath.Join(root, file.Name()), info}, processor}
		}
	}
	dir.stopWorkers()
	return nil
}

func (dir *Directory) ProcessFilesRec(root string, extensions []string, processor FileProcessor) error {
	err := dir.startWorkers()
	if err != nil {
		return err
	}

	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			switch {
			case errors.Is(err, syscall.ERROR_ACCESS_DENIED):
				return nil
			default:
				return err
			}
		}

		if !info.IsDir() {
			extension := filepath.Ext(path)
			for _, e := range extensions {
				if strings.EqualFold(extension, e) {
					dir.tasks <- task{FileInfo{path, info}, processor}
				}
			}
		}
		return nil
	})

	dir.stopWorkers()
	return err
}
