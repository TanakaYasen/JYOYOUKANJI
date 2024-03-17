<!DOCTYPE html>
<html>
    <head>
        <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
        <title>Go Web</title>
        <style>
            * {
                margin: 0;
            }

            .KanjiUnit {
                width: 100%;
                border: 1px whitesmoke solid;
                margin-top: 1em;
                margin-bottom: 1em;
                background-color: cornsilk;
            }
            .UnitHeader {
                display: flex;
            }
            .Kanji {
                color:darkmagenta;
                font-size: 48px;
                font-family: Verdana, Geneva, Tahoma, sans-serif;

            }
            .KanjiFreq {
                color: blueviolet;
                margin-left: auto;
            }
            .KanjiGrade {
                color:chocolate;
                margin-left: 10em;
                margin-right: 10em;
            }
            .KanjiYomi {
                background-color:darkseagreen;
            }
            .YomiRendering {
                color:midnightblue;
            }
            .Pos {
                font-size: 10px;
            }
            .Align {
                margin-left: auto;
            }
        </style>
    </head>
    <body>
        {{range .Units}}
        <div class="KanjiUnit"> 
            <div class="UnitHeader">
                <span class="Kanji"> {{.KanjiID}}  </span>
                <span class="KanjiFreq"> {{.Freq}}  </span>
                <span class="KanjiGrade"> {{.Grade}}  </span>
            </div>
            {{range .Readings}}
            <div class="KanjiYomi">
                <p>{{.Yomi}} <ul> {{range .Examples}} <li> {{.Word}}  <span class="YomiRendering">({{.Pron}})</span> <span class="Pos">{{.POS}}</span> <span class="Align"></span> {{.CnMeaning}} {{.EngMeaning}} </li> {{end}} </ul> </p>
            </div>
            {{end}}
        </div>
        {{end}}
    </body>
</html>