package main

import (
	"net/http"

	"github.com/shuaib-personal/storage/views/layouts"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		layouts.Layout("some title").Render(r.Context(), w)
	})
	http.ListenAndServe(":8080", nil)
}
