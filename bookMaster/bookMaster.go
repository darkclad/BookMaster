package bookMaster

import (
	"BookMaster/common"
	"BookMaster/fb2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var genres = map[string]struct{}{}

func Process(path string, fb *fb2.FB2) error {
	//genre := strings.TrimSpace(fb.Genre())
	//if _, ok := genres[genre]; ok {
	//	return
	//}
	//fmt.Printf("%s\n", genre)
	//genres[genre] = struct{}{}

	dir := "" //common.MakeOSSafeSpace(fb.Folder())
	if dir == "" {
		dir = "АВТОРЫ"
	}
	dest := filepath.Join("e://Temp//Test//", dir, strings.Title(common.MakeOSSafeSpace(fb.Author())))
	name := common.MakeOSSafe(fb.Name())
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}

	if name[0] == '0' {
		fmt.Println("Ooops")
	}

	name = filepath.Join(dest, name+filepath.Ext(path))

	for strings.Contains(name, "..") {
		name = strings.ReplaceAll(name, "..", ".")
	}
	err := os.MkdirAll(dest, 0777)
	if err != nil {
		return err
	}

	if nameStat, err := os.Stat(name); err == nil {

		pathStat, err := os.Stat(path)
		if err != nil {
			return err
		}

		if pathStat.Size() == nameStat.Size() {
			return errors.New("Book already exists")
		}

		i := 1
		ext := filepath.Ext(name)
		for {
			newName := name[0:len(name)-len(ext)] + "_copy_" + strconv.Itoa(i) + ext
			nameStat, err := os.Stat(newName)

			if os.IsNotExist(err) {
				name = newName
				break
			}

			if pathStat.Size() == nameStat.Size() {
				return errors.New("Book already exists")
			}

			i++
		}
	}

	return common.CopyFile(path, name)
}
