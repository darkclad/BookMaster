package common

import (
	"fmt"
	"golang.org/x/text/encoding/charmap"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var folders = map[string]string{
	"Adventure":              filepath.Join("Приключения", "Авторы"),
	"adventure":              filepath.Join("Приключения", "Авторы"),
	"adv_animal":             filepath.Join("Приключения", "Животные"),
	"adv_geo":                filepath.Join("Приключения", "География"),
	"adv_history":            filepath.Join("Приключения", "История"),
	"adv_indian":             filepath.Join("Приключения", "Индейцы"),
	"adv_maritime":           filepath.Join("Приключения", "Морские"),
	"adv_western":            filepath.Join("Приключения", "Вестерн"),
	"antique":                filepath.Join("Античная", "Авторы"),
	"antique_european":       filepath.Join("Античная", "Европейское"),
	"antique_myths":          filepath.Join("Античная", "Мифы"),
	"AU":                     filepath.Join("temp", "AU"),
	"biography":              filepath.Join("Биографии и Мемуары", "Авторы"),
	"children":               filepath.Join("Детское", "Авторы"),
	"child_adv":              filepath.Join("Детское", "Приключения"),
	"child_characters":       filepath.Join("Детское", "characters"),
	"child_det":              filepath.Join("Детское", "det"),
	"child_education":        filepath.Join("Детское", "Образование"),
	"child_prose":            filepath.Join("Детское", "Проза"),
	"child_sf":               filepath.Join("Детское", "Фантастика"),
	"child_tale":             filepath.Join("Детское", "Сказки"),
	"city_fantasy":           filepath.Join("Детское", "Фэнтези"),
	"comp_www":               filepath.Join("Компютеры", "Интернет"),
	"design":                 filepath.Join("Дизайн", ""),
	"detective":              filepath.Join("Детектив", "Авторы"),
	"det_action":             filepath.Join("Детектив", "Приключения"),
	"det_classic":            filepath.Join("Детское", "Классика"),
	"det_espionage":          filepath.Join("Детское", "Шпионаж"),
	"det_hard":               filepath.Join("Детское", "Hard"),
	"det_history":            filepath.Join("Детское", "Исторический"),
	"det_irony":              filepath.Join("Детское", "Иронический"),
	"det_political":          filepath.Join("Детское", "Политический"),
	"dragon_fantasy":         filepath.Join("Детское", "Фэнтези"),
	"dramaturgy":             filepath.Join("Драматургия", ""),
	"economics":              filepath.Join("Экономика", ""),
	"entert_humor":           filepath.Join("Юмор", "Авторы"),
	"Fairy-tale":             filepath.Join("Сказки", "Авторы"),
	"fairy_fantasy":          filepath.Join("Сказки", "Фэнтези"),
	"fanfiction":             filepath.Join("fanfiction", ""),
	"fantasy_alt_hist":       filepath.Join("Фантастика", "Альтернативная"),
	"fantasy_fight":          filepath.Join("Фантастика", "Приключения"),
	"foreign_children":       filepath.Join("Иностранная", "Детское"),
	"foreign_contemporary":   filepath.Join("Иностранная", "Современное"),
	"foreign_fantasy":        filepath.Join("Иностранная", "Фэнтези"),
	"foreign_prose":          filepath.Join("Иностранная", "Проза"),
	"foreign_sf":             filepath.Join("Иностранная", "Фантастика"),
	"General":                filepath.Join("temp", ""),
	"historical_fantasy":     filepath.Join("Фантастика", "Историческая"),
	"home":                   filepath.Join("temp", ""),
	"home_crafts":            filepath.Join("temp", ""),
	"home_health":            filepath.Join("temp", ""),
	"home_pets":              filepath.Join("temp", ""),
	"home_sex":               filepath.Join("temp", ""),
	"humor":                  filepath.Join("Юмор", "Авторы"),
	"humor_fantasy":          filepath.Join("Фантастика", "Юмор"),
	"humor_prose":            filepath.Join("Проза", "Юмор"),
	"humor_verse":            filepath.Join("Юмор", "verse"),
	"literature_adv":         filepath.Join("Приключения", "Авторы"),
	"literature_classics":    filepath.Join("Классика", "Авторы"),
	"literature_erotica":     filepath.Join("Любовные", "Эротика"),
	"literature_history":     filepath.Join("История", "Авторы"),
	"literature_short":       filepath.Join("Рассказы", "Авторы"),
	"literature_su_classics": filepath.Join("Классика", "Советское"),
	"litrpg":                 filepath.Join("Фантастика", "ЛитРПГ"),
	"love":                   filepath.Join("Любовные", "Авторы"),
	"love_contemporary":      filepath.Join("Любовные", "Современное"),
	"love_detective":         filepath.Join("Любовные", "Детектив"),
	"love_erotica":           filepath.Join("Любовные", "Эротика"),
	"love_fantasy":           filepath.Join("Любовные", "Фэнтези"),
	"love_hard":              filepath.Join("Любовные", "Порно"),
	"love_history":           filepath.Join("Любовные", "Историческое"),
	"love_sf":                filepath.Join("Любовные", "Фантастика"),
	"love_short":             filepath.Join("Любовные", "Короткое"),
	"magician_book":          filepath.Join("Магия", "Авторы"),
	"marketing":              filepath.Join("temp", "marketing"),
	"mystery":                filepath.Join("temp", "mystery"),
	"narrative":              filepath.Join("temp", "narrative"),
	"nonfiction":             filepath.Join("temp", "nonfiction"),
	"nonf_biography":         filepath.Join("temp", "nonf_biography"),
	"nonf_criticism":         filepath.Join("temp", "nonf_criticism"),
	"nonf_publicism":         filepath.Join("temp", "nonf_publicism"),
	"nsf":                    filepath.Join("temp", "nsf"),
	"other":                  filepath.Join("temp", "other"),
	"poetry":                 filepath.Join("Поэзия", "Авторы"),
	"popadanec":              filepath.Join("Фантастика", "Попаданцы"),
	"POV":                    filepath.Join("temp", "POV"),
	"proce":                  filepath.Join("Проза", "Авторы"),
	"prose":                  filepath.Join("Проза", "Авторы"),
	"prose_classic":          filepath.Join("Проза", "Классика"),
	"prose_contemporary":     filepath.Join("Проза", "Современное"),
	"prose_counter":          filepath.Join("Проза", "Современное"),
	"prose_history":          filepath.Join("Проза", "Историческая"),
	"prose_military":         filepath.Join("Проза", "Военная"),
	"prose_rus_classic":      filepath.Join("Проза", "Русская", "Классика"),
	"prose_su_classics":      filepath.Join("Проза", "Советская", "Классика"),
	"reference":              filepath.Join("temp", "reference"),
	"ref_guide":              filepath.Join("temp", "ref_guide"),
	"ref_ref":                filepath.Join("temp", "ref_ref"),
	"religion_esoterics":     filepath.Join("temp", "religion_esoterics"),
	"religion_rel":           filepath.Join("temp", "religion_rel"),
	"roman":                  filepath.Join("Романы", "Авторы"),
	"romance_fantasy":        filepath.Join("Фантастика", "Фэнтези"),
	"romance_sf":             filepath.Join("Фантастика", "Романы"),
	"russian_contemporary":   filepath.Join("Проза", "Русская", "Современное"),
	"russian_fantasy":        filepath.Join("Фантастика", "Русское Фэнтези"),
	"science":                filepath.Join("temp", "science"),
	"Science Fiction":        filepath.Join("Фантастика", "Авторы"),
	"sci_biology":            filepath.Join("temp", "sci_biology"),
	"sci_chem":               filepath.Join("temp", "sci_chem"),
	"sci_culture":            filepath.Join("temp", "sci_culture"),
	"sci_history":            filepath.Join("temp", "sci_history"),
	"sci_juris":              filepath.Join("temp", "sci_juris"),
	"sci_linguistic":         filepath.Join("temp", "sci_linguistic"),
	"sci_math":               filepath.Join("temp", "sci_math"),
	"sci_philosophy":         filepath.Join("temp", "sci_philosophy"),
	"sci_phys":               filepath.Join("temp", "sci_phys"),
	"sci_politics":           filepath.Join("temp", "sci_politics"),
	"sci_psychology":         filepath.Join("temp", "sci_psychology"),
	"sci_transport":          filepath.Join("temp", "sci_transport"),
	"SF":                     filepath.Join("Фантастика", "Авторы"),
	"sf":                     filepath.Join("Фантастика", "Авторы"),
	"sf_action":              filepath.Join("Фантастика", "Приключения"),
	"sf_cyberpunk":           filepath.Join("Фантастика.Киберпанк"),
	"sf_detective":           filepath.Join("Фантастика", "Детектив"),
	"sf_epic":                filepath.Join("Фантастика", "Эпическая"),
	"sf_erotic":              filepath.Join("Фантастика", "Эротика"),
	"sf_etc":                 filepath.Join("Фантастика", "Другое"),
	"sf_fantasy":             filepath.Join("Фантастика", "Фэнтези"),
	"sf_fantasy_city":        filepath.Join("Фантастика", "Городское Фэнтези"),
	"sf_heroic":              filepath.Join("Фантастика", "Героическая"),
	"sf_history":             filepath.Join("Фантастика", "Историческая"),
	"sf_history_avant":       filepath.Join("Фантастика", "Историческая Авантюра"),
	"sf_horror":              filepath.Join("Фантастика", "Ужасы"),
	"sf_humor":               filepath.Join("Фантастика", "Юмор"),
	"sf_irony":               filepath.Join("Фантастика", "Ирония"),
	"sf_litRPG":              filepath.Join("Фантастика", "ЛитРПГ"),
	"sf_mystic":              filepath.Join("Фантастика", "Мистика"),
	"sf_postapocalyptic":     filepath.Join("Фантастика", "ПостАп"),
	"sf_social":              filepath.Join("Фантастика", "Социальная"),
	"sf_space":               filepath.Join("Фантастика", "Космическая"),
	"sf_space_opera":         filepath.Join("Фантастика", "КосмоОпера"),
	"sf_technofantasy":       filepath.Join("Фантастика", "Фэнтези Техно"),
	"slash":                  filepath.Join("temp", "slash"),
	"story":                  filepath.Join("temp", "story"),
	"thriller":               filepath.Join("temp", "thriller"),
	"unfinished":             filepath.Join("temp", "unfinished"),
	"vampire_book":           filepath.Join("temp", "vampire_book"),
	"ya":                     filepath.Join("temp", "ya"),
	"Биографии и Мемуары":    filepath.Join("Биографии и Мемуары", "Авторы"),
	"Фэнтези":                filepath.Join("Фантастика", ""),
	"Эротика":                filepath.Join("Любовные", "Эротика"),
}

func DecodeWindows1251(str string) string {
	dec := charmap.Windows1251.NewDecoder()
	decodedStr, err := dec.String(str)
	if err != nil {
		return decodedStr
	}
	return str
}

func CopyFile(src string, dest string) error {

	// Open the original file
	originalFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer originalFile.Close()

	// Create new file
	newFile, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer newFile.Close()

	// Copy the contents of originalFile to newFile
	_, err = io.Copy(newFile, originalFile)
	if err != nil {
		return err
	}

	// Copy file permissions from original file
	originalInfo, err := originalFile.Stat()
	if err != nil {
		return err
	}
	err = os.Chmod(dest, originalInfo.Mode())
	if err != nil {
		return err
	}
	return nil
}

func Folder(key string) string {
	if folder, ok := folders[key]; ok && folder != "" {
		return folder
	}
	return filepath.Join("temp", key)
}

func MakeOSSafeSpace(str string) string {
	charsToRemove := []string{"/", ":", "*", "?", "<", ">", "|"}
	for _, char := range charsToRemove {
		str = strings.ReplaceAll(str, char, "")
	}

	str = strings.Trim(str, " ")
	str = strings.ReplaceAll(str, " ", ".")

	return str
}

func MakeOSSafe(str string) string {
	charsToRemove := []string{"/", ":", "*", "?", "<", ">", "|", "\""}
	charsToReplace := []string{" (СИ)", "(СИ)"}
	for _, char := range charsToRemove {
		str = strings.ReplaceAll(str, char, "")
	}
	for _, char := range charsToReplace {
		str = strings.ReplaceAll(str, char, "")
	}

	str = strings.TrimLeft(str, " ")

	return str
}

func MakeOSSafeRegex(str string) string {
	// Regular expression to match special characters
	reg, err := regexp.Compile("[^a-zA-Z0-9.]+")

	if err != nil {
		fmt.Println(err)
		return MakeOSSafeSpace(str)
	}

	// Replace special characters with empty space
	processedFileName := reg.ReplaceAllString(str, "")

	return MakeOSSafe(processedFileName)
}

func RemoveFile(path string) error {
	err := os.Remove(path)
	return err
}

func RemoveFileAndDirIfEmpty(path string) error {
	err := os.Remove(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)

	files, err := os.ReadDir(dir)
	if len(files) == 0 {
		os.RemoveAll(dir)
	}
	return nil
}
