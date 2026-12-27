package misc

import (
	"os"

	markdown "github.com/MichaelMure/go-term-markdown"
)

func main() {
	path := "README.md"
	source, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	err = markdown.Render(os.Stdout, source, 80, 6)
	if err != nil {
		panic(err)
	}
}
