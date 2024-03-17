package main

import (
	"encoding/xml"
	"html/template"
	"io"
	"log"
	"os"
	"strings"
)

var accentMap = map[string]string{
	"0": "⓪",
	"1": "①",
	"2": "②",
	"3": "③",
	"4": "④",
	"5": "⑤",
	"6": "⑥",
	"7": "⑦",
	"8": "⑧",
	"9": "⑨",
	"":  "",
}

var gradeMap = map[int]string{
	1: "小一", 2: "小二", 3: "小三",
	4: "小四", 5: "小五", 6: "小六",
	7: "中一", 8: "中二", 9: "中三",
}

var posMap = map[string]string{"N": "名詞", "P": "代詞", "NA": "形容動詞", "adj": "adj", "no": "~の", "adv": "adv",
	"j5": "自五", "j1": "自一", "t5": "他五", "t1": "他一", "js": "自サ", "ts": "他サ", "jts": "自他サ",
	"5i": "自五", "1i": "自一", "5t": "他五", "1t": "他一",
	"jt1": "自他一", "jt5": "自他五"}

func wrapPron(kana, pa string) string {
	return kana + accentMap[pa]
}

func scriptSpliter(kanji, kana string) string {
	arr := strings.Split(kana, "`")
	if len(arr) > 1 {
		return `<div class="">` + arr[0] + arr[1] + `</div>`
	}
	return `<div>` + arr[0] + `</div>`
}

/*
<Dict>

	<kanji	id="字" freq="205" jlpt="2" gr="4" lv="10" >
		<r on="ジ" >
			<ex	 word="漢字" pron="かんじ" pa="1" pos="N" jlpt="5" cn="漢字" eng="Chinese character" />
			<ex	 word="文字" pron="もじ" 	pa="1"	cn="文字/文章" />
			<ex	 word="赤字" pron="あかじ"  pa="0" cn="入不敷出，亏空，赤字">
				<sentence> 今月は赤字になった。</sentence>
			</ex>
		</r>
		<r kun="あざ" kk="字" pa="2" pos="N" jlpt="4">
		</r>
		<r nfu="字む(はぐくむ)・あざな" >
		</r>
	</kanji>

</Dict>
*/
type XmlDict struct {
	XMLName     xml.Name   `xml:"Dict"`
	Kanjis      []XmlKanji `xml:"kanji"`
	Description string     `xml:",innerxml"`
}

type XmlKanji struct {
	XMLName xml.Name  `xml:"kanji"`
	ID      string    `xml:"id,attr"`
	Freq    string    `xml:"freq,attr"`
	JLPT    string    `xml:"jlpt,attr"`
	Grade   string    `xml:"gr,attr"`
	Alter   string    `xml:"alt,attr"`
	Reads   []XmlRead `xml:"r"`
}

type XmlRead struct {
	XMLName      xml.Name   `xml:"r"`
	OnYomi       string     `xml:"on,attr"`
	KunYomi      string     `xml:"kun,attr"`
	PitchAccent  string     `xml:"pa,attr"`
	JLPT         string     `xml:"jlpt,attr"`
	PartOfSpeech string     `xml:"pos,attr"`
	Examples     []XmlEword `xml:"ex"`
}

type XmlEword struct {
	XMLName        xml.Name `xml:"ex"`
	Word           string   `xml:"word,attr"`
	Pronoucation   string   `xml:"pron,attr"`
	PitchAccent    string   `xml:"pa,attr"`
	PartOfSpeech   string   `xml:"pos,attr"`
	JLPT           string   `xml:"jlpt,attr"`
	ChineseMeaning string   `xml:"cn,attr"`
	EnglishMeaning string   `xml:"en,attr"`
	SeeAlso        string   `xml:"ref,attr"`
}

type Dictionary struct {
	Count       int
	ParsedFiles []*XmlDict
}

type HtmlKanjiYomikata struct {
	Yomi     string
	Examples []HtmlWordExample
}

type HtmlWordExample struct {
	Word       string
	Pron       string
	EngMeaning string
	CnMeaning  string
	POS        string
}
type HtmlKanjiUnit struct {
	KanjiID  string
	Freq     string
	JLPT     string
	Grade    string
	Readings []HtmlKanjiYomikata
}

type HtmlDictionary struct {
	Units []*HtmlKanjiUnit
}

func (d *Dictionary) ReadFile(path string) {

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalln(err)
	}
	defer f.Close()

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

func (d *Dictionary) DumpAsHtml(tmplFile string, htmlFile io.Writer) error {
	var htmlWhole *HtmlDictionary = new(HtmlDictionary)
	for _, parsed := range d.ParsedFiles {
		for _, kanji := range parsed.Kanjis {
			u := &HtmlKanjiUnit{
				KanjiID: kanji.ID,
				Freq:    "-" + kanji.Freq,
				Grade:   kanji.Grade,
				JLPT:    "N" + kanji.JLPT,
			}
			u.Readings = make([]HtmlKanjiYomikata, len(kanji.Reads))
			for _, read := range kanji.Reads {
				examples := make([]HtmlWordExample, 0)
				for _, ex := range read.Examples {
					examples = append(examples, HtmlWordExample{
						Word:       ex.Word,
						Pron:       wrapPron(ex.Pronoucation, ex.PitchAccent),
						EngMeaning: ex.EnglishMeaning,
						CnMeaning:  ex.ChineseMeaning,
						POS:        posMap[ex.PartOfSpeech],
					})
				}
				if len(read.OnYomi) > 0 {
					u.Readings = append(u.Readings, HtmlKanjiYomikata{
						read.OnYomi,
						examples,
					})
				} else if len(read.KunYomi) > 0 {
					u.Readings = append(u.Readings, HtmlKanjiYomikata{
						read.KunYomi,
						examples,
					})
				}
			}
			htmlWhole.Units = append(htmlWhole.Units, u)
		}
	}

	tmpl, err := template.ParseFiles(tmplFile)
	if err != nil {
		return err
	}
	err = tmpl.Execute(htmlFile, htmlWhole)
	return err
}
