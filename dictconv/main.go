package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-yaml/yaml"
)

type ServerConfig struct {
	SrcDir      string `yaml:"dict"`
	HttpService string `yaml:"service"`
	LogFile     string `yaml:"logfile"`
}

type DictServer struct {
	cfg  ServerConfig
	dict *Dictionary
}

func (s *DictServer) Setup() error {

	f, err := os.OpenFile("config.yaml", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}

	err = yaml.Unmarshal(data, &s.cfg)
	if err != nil {
		return err
	}

	s.dict = new(Dictionary)
	err = filepath.Walk(s.cfg.SrcDir, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}

		s.dict.ReadFile(path)
		return nil
	})

	if err != nil {
		log.Fatalln(err)
	}

	return nil
}

func (s *DictServer) Run() error {

	http.HandleFunc("/", s.handleHttp)

	err := http.ListenAndServe(s.cfg.HttpService, nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
	return nil
}

func main() {
	var myServer = new(DictServer)
	myServer.Setup()

	fmt.Println("Count", myServer.dict.Count)
	myServer.Run()
}
