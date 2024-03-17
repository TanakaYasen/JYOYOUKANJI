
function extractPartial(item) {
    let list = ``;
    for (let row of item.rows) {
        let w = row.uri;
        let r = row.jpn[0].r[0]["_"];
        let jlpt = row.jlpt || "0"
        let pos = row.en[0].pos.join('/')
        let kj = w["_"];
        let s = w.s;

        list += `<ex word="${w}" pron="${r}" jlpt="${jlpt}" pos="${pos}"></ex>`
    }
    return list;
}

function extractDefination(item) {
    return ""
}

function extractKeyResult(str) {
    let js = decodeJSON(str);
    let outputxml = "";
    let core = js.search["dict=words&query=%s"];

    let row = core.altResult[0].rows[0];

    outputxml = `<kanji id="${row.k}" freq="${row.freq}" jlpt="${row.jlpt}" gr="${row.gr}" en="${row.eng}">`

    if (row.on) {
        for (var i = 0; i < row.on.length; i++) {
            outputxml += `<r on="${row.on[i]}"></r>\n`;
        }
    }
    if (row.kun) {
        for (var i = 0; i < row.kun.length; i++) {
            outputxml += `<r kun="${row.kun[i]}"></r>\n`;
        }
    }

    for (let item of core.items) {
        if (item.title == "Kanji definition:") {
            extractDefination(item)
        } else if (item.title == "Partial results:") {
           outputxml += extractPartial(item)
        }
    }
    outputxml += `</kanji>`
    return outputxml;
}
