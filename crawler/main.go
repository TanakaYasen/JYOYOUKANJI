package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"regexp"

	"github.com/dop251/goja"
)

type Console struct{}

func (*Console) Log(msg ...interface{}) {
	fmt.Println(msg...)
}

func main() {
	keyword := "音"
	escapedKeyword := url.PathEscape(keyword)

	url := fmt.Sprintf("https://tangorin.com/words?search=%s", escapedKeyword)

	// 创建自定义的HTTP请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("创建请求出错:", err)
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")

	// 创建自定义的HTTP客户端
	client := &http.Client{}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("发送请求出错:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	html := string(data)

	// 定义正则表达式模式
	pattern := `<script>window.*window.__PRELOADED_STATE=(.+);</script>`

	// 编译正则表达式
	reg := regexp.MustCompile(pattern)

	// 查找匹配的文本
	matches := reg.FindAllStringSubmatch(html, -1)

	// 输出匹配结果

	if len(matches) > 0 {
		vm := goja.New()

		vm.Set("console", &Console{})
		// 注册全局函数供 Goja 使用
		vm.Set("decodeJSON", func(jsonStr string) (interface{}, error) {
			var data interface{}
			err := json.Unmarshal([]byte(jsonStr), &data)
			return data, err
		})

		vm.Set("encodeJSON", func(data interface{}) (string, error) {
			jsonBytes, err := json.Marshal(data)
			return string(jsonBytes), err
		})

		// js.search["dict=kanji&uri=%s"].items[0].rows[0~m]
		// js.search["dict=kanji&uri=%s"].altResult

		jsScript, _ := ioutil.ReadFile("ox.js")
		_, err := vm.RunString(fmt.Sprintf(string(jsScript), escapedKeyword))
		if err != nil {
			panic(err)
		}

		var extractKeyResult func(string) string
		err = vm.ExportTo(vm.Get("extractKeyResult"), &extractKeyResult)
		if err != nil {
			panic(err)
		}

		jsonData := extractKeyResult(matches[0][1])
		var data interface{}
		err = json.Unmarshal([]byte(jsonData), &data)
		if err != nil {
			fmt.Println(jsonData)
			fmt.Println("Error:", err)
			return
		}

		formattedJSON, err := json.MarshalIndent(data, "", "	")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println(formattedJSON)
	}
}
