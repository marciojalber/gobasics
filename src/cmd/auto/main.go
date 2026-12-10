// Package main provides the function to generate codes.
package main

import (
	"html/template"
	"log"
	"os"
	"strings"
)

var data = map[string]any{
	"defaultLang": "en",
	"langList":    []string{"en", "pt-br"},
}

func main() {
	t, err := template.ParseFiles("cmd/auto/config.tpl")
	if err != nil {
		log.Fatal(err.Error())
	}

	f, err := os.Create("config/lang.go")
	if err != nil {
		log.Fatal(err.Error())
	}

	langList, ok := data["langList"].([]string)
	if !ok {
		log.Fatal("Was expected a list of strings in for 'langList'.")
	}

	data["lngLst"] = template.HTML(
		"\"" + strings.Join(langList, "\",\"") + "\"",
	)
	t.Execute(f, data)
}
