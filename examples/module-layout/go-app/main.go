package main

import (
	"fmt"

	"example.com/gom-textkit"
)

func main() {
	slug := textkit.MakeSlug(textkit.CaseStyle_Lower{}, "Hello, Go modules!")
	fmt.Println(textkit.SlugText(slug))
}
