package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "HTML Renderer - Render HTML to terminal with colors\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s [options] [file]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s file.html              # Render HTML file\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  cat file.html | %s        # Render from stdin\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  curl https://example.com | %s\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  echo '<h1>Hello</h1>' | %s\n", os.Args[0])
	}

	flag.Parse()

	var html string
	var err error

	args := flag.Args()

	if len(args) == 0 {
		// Read from stdin
		html, err = readStdin()
	} else {
		// Read from file
		html, err = readFile(args[0])
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	renderer := NewRenderer()
	output, err := renderer.Render(html)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(output)
}

func readStdin() (string, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("failed to read stdin: %w", err)
	}
	return string(data), nil
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	return string(data), nil
}
