package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"text/template"
)

type Dictionary struct {
	Count       int
	ParsedFiles []*XmlDict
}

type HtmlKanjiUnit struct {
	KanjiID string
}
type HtmlDictionary struct {
	Units []*HtmlKanjiUnit
}

func (d *Dictionary) ReadFile(path string) {
	fmt.Println(path)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalln(err)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		log.Fatalln(err)
	}

	var parsedDict XmlDict
	err = xml.Unmarshal(data, &parsedDict)
	if err != nil {
		log.Fatalln(err)
	}

	d.Count += len(parsedDict.Kanjis)

	d.ParsedFiles = append(d.ParsedFiles, &parsedDict)
}

func (d *Dictionary) DumpAsHtml(htmlPath string) error {
	var htmlWhole *HtmlDictionary = new(HtmlDictionary)
	for _, parsed := range d.ParsedFiles {
		for _, kanji := range parsed.Kanjis {
			htmlWhole.Units = append(htmlWhole.Units, &HtmlKanjiUnit{
				KanjiID: kanji.ID,
			})
		}
	}

	htmlFile, err := os.OpenFile(htmlPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer htmlFile.Close()

	tmpl, err := template.ParseFiles("templ.html")
	if err != nil {
		return err
	}
	err = tmpl.Execute(htmlFile, htmlWhole)
	return err
}

func (d *Dictionary) ReadKanjiUnit() {

}

func main() {

	var d *Dictionary = new(Dictionary)

	root := "../kanji"
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}

		d.ReadFile(path)
		return nil
	})

	if err != nil {
		log.Fatalln(err)
	}

	d.DumpAsHtml("./Output.html")
	fmt.Println("Count", d.Count)
}
