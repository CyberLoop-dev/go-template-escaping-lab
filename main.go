package main

import (
	"bytes"
	"fmt"
	"html/template"
)

type Card struct {
	Title string
	Body  string
	Link  string
}

func render(label, source string, data Card) {
	tmpl, err := template.New(label).Parse(source)
	if err != nil {
		fmt.Printf("%s: template parse error: %v\n", label, err)
		return
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		fmt.Printf("%s: render error: %v\n", label, err)
		return
	}
	fmt.Printf("%s\n%s\n", label, output.String())
}

func main() {
	data := Card{
		Title: `<strong>Untrusted title</strong>`,
		Body:  `Text with "quotes" & angle brackets <tag>`,
		Link:  "data:text/plain,not-a-navigation-target",
	}

	fmt.Println("Go html/template escaping lab")
	fmt.Println("Original title:", data.Title)
	fmt.Println("Original body: ", data.Body)
	fmt.Println()

	render("HTML text and attribute contexts:", `<article title="{{.Title}}"><h2>{{.Title}}</h2><p>{{.Body}}</p></article>`, data)
	render("URL attribute context:", `<a href="{{.Link}}">Open sample</a>`, data)

	fmt.Println("\nInspect the rendered strings as text. html/template applies context-aware escaping; do not bypass it for untrusted values.")
}
