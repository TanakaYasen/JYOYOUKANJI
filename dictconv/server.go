package main

import (
	"net/http"
)

func (s *DictServer) handleHttp(w http.ResponseWriter, r *http.Request) {
	s.dict.DumpAsHtml("web.tpl", w)
}
