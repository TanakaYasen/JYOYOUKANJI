package main

import (
	"encoding/xml"
)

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
	Reads   []XmlRead `xml:"r"`
	Alter   string    `xml:"alt,attr"`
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
