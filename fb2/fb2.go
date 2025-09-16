package fb2

import (
	"BookMaster/common"
	"bytes"
	"encoding/xml"
	"golang.org/x/net/html/charset"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const EXTENSION_FB2 = ".fb2"

type author struct {
	FirstName string `xml:"first-name"`
	LastName  string `xml:"last-name"`
	NickName  string `xml:"nick-name"`
	Nickname  string `xml:"nickname"`
}

type sequence struct {
	Number int    `xml:"number,attr"`
	Name   string `xml:"name,attr"`
}
type titleInfo struct {
	Author []author   `xml:"author"`
	Genres []string   `xml:"genres"`
	Genre  string     `xml:"genre"`
	Title  string     `xml:"book-title"`
	Lang   string     `xml:"lang"`
	Seq    []sequence `xml:"sequence"`
}

type description struct {
	TitleInfo titleInfo `xml:"title-info"`
}

type paragraph struct {
	Title []string `xml:"strong"`
	lines []string
}

type section struct {
	Paragraphs []paragraph `xml:"p"`
}

type body struct {
	Sections []section `xml:"section"`
}

type fictionBook struct {
	XMLName     xml.Name    `xml:"FictionBook"`
	Description description `xml:"description"`
	Body        body        `xml:"body"`
}

type FB2 struct {
	path string
	book fictionBook
}

func (fb *fictionBook) isValid() bool {
	ti := fb.Description.TitleInfo
	if len(ti.Author) == 0 ||
		ti.Genre == "" ||
		ti.Title == "" {
		return false
	}

	if ti.Author[0].FirstName == "" && ti.Author[0].LastName == "" {
		return true
	}

	return true
}

func ReadFromBytes(path string, data []byte) (*FB2, error) {
	var book fictionBook

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	err := decoder.Decode(&book)
	if err != nil && !book.isValid() {
		return nil, err
	}
	return &FB2{path: path, book: book}, nil

}

func Open(path string) (*FB2, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return ReadFromBytes(path, data)
}

func IsFB2(path string) bool {
	ext := filepath.Ext(path)
	return strings.EqualFold(ext, EXTENSION_FB2)
}

func (fb *FB2) Genre() string {
	return fb.book.Description.TitleInfo.Genre
}

func (fb *FB2) Folder() string {
	return common.Folder(fb.book.Description.TitleInfo.Genre)
}

func (fb *FB2) AuthorFirstName(n int) string {
	authors := fb.book.Description.TitleInfo.Author
	if len(authors) > n {
		return authors[n].FirstName
	}
	return ""
}

func (fb *FB2) AuthorLastName(n int) string {
	authors := fb.book.Description.TitleInfo.Author
	if len(authors) > n {
		return authors[n].LastName
	}

	return ""
}

func (fb *FB2) AuthorNickname(n int) string {
	authors := fb.book.Description.TitleInfo.Author
	if len(authors) > n {

		if !strings.EqualFold(authors[n].NickName, "") {
			return authors[n].NickName
		}

		return authors[n].Nickname
	}
	return ""
}

func (fb *FB2) Author() string {
	name := fb.AuthorNickname(0)
	fn := fb.AuthorFirstName(0)
	ln := fb.AuthorLastName(0)
	if ln != "" && fn != "" {
		name = ln + "." + fn
	} else if ln != "" {
		name = ln
	} else if fn != "" {
		name = fn
	}

	if strings.EqualFold(name, "Admin") {
		sections := fb.book.Body.Sections
		if len(sections) > 0 && len(sections[0].Paragraphs) > 0 && len(sections[0].Paragraphs[0].Title) > 0 {
			title := strings.Trim(sections[0].Paragraphs[0].Title[0], " ")
			if !strings.EqualFold(title, "") {
				name = title
			}
		}
	}

	return name
}

func (fb *FB2) Name() string {
	ti := fb.book.Description.TitleInfo
	if len(ti.Seq) > 0 {
		if !strings.EqualFold(ti.Seq[0].Name, "") {
			if ti.Seq[0].Number > 0 {
				return ti.Seq[0].Name + "-" + strconv.Itoa(ti.Seq[0].Number)
			}
			return ti.Seq[0].Name
		}
	}
	if strings.HasPrefix(ti.Title, "i ") {
		sections := fb.book.Body.Sections
		if len(sections) > 0 && len(sections[0].Paragraphs) > 1 {
			return sections[0].Paragraphs[1].Title[0]
		}
	}
	return ti.Title
}
