package main

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"golang.org/x/net/html"
)

type Renderer struct {
	output        strings.Builder
	indentLevel   int
	inPre         bool
	inHeading     string // "h1", "h2", or ""
	listCounters  []int
	linkURLs      []string
	linkCounter   int
	lastWasText   bool
	needsSpace    bool
	currentLine   strings.Builder
	lineWidth     int
	maxWidth      int
}

func NewRenderer() *Renderer {
	return &Renderer{
		listCounters: []int{},
		linkURLs:     []string{},
		maxWidth:     100, // Total max width including everything
	}
}

func (r *Renderer) Render(htmlContent string) (string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	r.traverse(doc)
	
	// Flush any remaining text in the current line
	r.flushLine()

	// Add link references at the end
	if len(r.linkURLs) > 0 {
		r.output.WriteString("\n")
		r.output.WriteString(color.New(color.FgCyan, color.Bold).Sprint(strings.Repeat("━", 100)))
		r.output.WriteString("\n")
		r.output.WriteString(color.New(color.FgCyan, color.Bold).Sprint("Links:\n"))
		for i, url := range r.linkURLs {
			r.output.WriteString(color.New(color.FgCyan).Sprintf("[%d] %s\n", i+1, url))
		}
	}

	return r.output.String(), nil
}

func (r *Renderer) traverse(n *html.Node) {
	if n.Type == html.ElementNode {
		r.handleElement(n)
	} else if n.Type == html.TextNode {
		r.handleText(n)
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		r.traverse(c)
	}

	if n.Type == html.ElementNode {
		r.handleElementClose(n)
	}
}

func (r *Renderer) handleElement(n *html.Node) {
	switch n.Data {
	case "h1":
		r.writeRaw("\n")
		// Total width: 2 (║ ) + 92 content + 4 ( ║) + 2 borders = 100
		r.writeRaw(color.New(color.FgMagenta, color.Bold).Sprint("╔" + strings.Repeat("═", 98) + "╗\n║ "))
		r.inHeading = "h1"
	case "h2":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgCyan, color.Bold).Sprint("┌" + strings.Repeat("─", 98) + "┐\n│ "))
		r.inHeading = "h2"
	case "h3":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgBlue, color.Bold).Sprint("▶ "))
	case "h4":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgYellow, color.Bold).Sprint("● "))
	case "h5":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgGreen, color.Bold).Sprint("◆ "))
	case "h6":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgWhite, color.Bold).Sprint("■ "))
	case "p":
		r.writeRaw("\n")
	case "br":
		r.writeRaw("\n")
	case "hr":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgWhite).Sprint(strings.Repeat("─", 100)))
		r.writeRaw("\n")
	case "strong", "b":
		// Bold text will be handled in text node
	case "em", "i":
		// Italic text will be handled in text node
	case "code":
		if !r.inPre {
			// Code styling handled in applyStyle
		}
	case "pre":
		r.writeRaw("\n")
		r.writeRaw(color.New(color.FgCyan).Sprint("┌" + strings.Repeat("─", 98) + "┐\n"))
		r.inPre = true
	case "ul":
		r.writeRaw("\n")
	case "ol":
		r.writeRaw("\n")
		r.listCounters = append(r.listCounters, 1)
	case "li":
		r.flushLine()
		r.output.WriteString(r.indent())
		if len(r.listCounters) > 0 {
			// Ordered list
			count := r.listCounters[len(r.listCounters)-1]
			r.output.WriteString(color.New(color.FgYellow, color.Bold).Sprintf("%d. ", count))
			r.listCounters[len(r.listCounters)-1]++
		} else {
			// Unordered list
			r.output.WriteString(color.New(color.FgGreen, color.Bold).Sprint("• "))
		}
		r.lastWasText = false
		r.needsSpace = false
	case "a":
		href := getAttr(n, "href")
		if href != "" {
			r.linkCounter++
			r.linkURLs = append(r.linkURLs, href)
			r.currentLine.WriteString(color.New(color.FgBlue, color.Underline).Sprint(""))
		}
	case "blockquote":
		r.writeRaw("\n")
		r.indentLevel++
	case "div", "section", "article":
		// Container elements
	case "span":
		// Inline element
	case "table":
		r.writeRaw("\n")
	case "tr":
		r.writeRaw("\n")
	case "td", "th":
		r.flushLine()
		r.output.WriteString("│ ")
		r.lastWasText = false
		r.needsSpace = false
	case "head", "script", "style":
		// Skip these elements and their children
		skipChildren(n)
	}
}

func (r *Renderer) handleElementClose(n *html.Node) {
	switch n.Data {
	case "h1":
		r.flushLine()
		r.inHeading = ""
		r.output.WriteString(color.New(color.FgMagenta, color.Bold).Sprint("\n╚" + strings.Repeat("═", 98) + "╝"))
		r.output.WriteString("\n")
	case "h2":
		r.flushLine()
		r.inHeading = ""
		r.output.WriteString(color.New(color.FgCyan, color.Bold).Sprint("\n└" + strings.Repeat("─", 98) + "┘"))
		r.output.WriteString("\n")
	case "h3", "h4", "h5", "h6":
		r.flushLine()
		r.output.WriteString("\n")
	case "p":
		r.flushLine()
		r.output.WriteString("\n")
	case "code":
		if !r.inPre {
			// Code styling handled in applyStyle
		}
	case "pre":
		r.flushLine()
		r.output.WriteString(color.New(color.FgCyan).Sprint("└" + strings.Repeat("─", 98) + "┘"))
		r.output.WriteString("\n")
		r.inPre = false
	case "ol":
		if len(r.listCounters) > 0 {
			r.listCounters = r.listCounters[:len(r.listCounters)-1]
		}
	case "li":
		r.flushLine()
		r.output.WriteString("\n")
	case "a":
		href := getAttr(n, "href")
		if href != "" {
			r.currentLine.WriteString(color.New(color.FgBlue).Sprintf("[%d]", r.linkCounter))
			r.currentLine.WriteString(color.New(color.Reset).Sprint(""))
		}
	case "blockquote":
		r.indentLevel--
	case "tr":
		r.flushLine()
		r.output.WriteString("│\n")
	}
}

func (r *Renderer) handleText(n *html.Node) {
	// Skip text in head, script, style elements
	if shouldSkipText(n) {
		return
	}

	text := n.Data
	
	// Handle pre-formatted text differently
	if r.inPre {
		r.flushLine()
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			// Skip completely empty lines
			if line == "" {
				continue
			}
			// Max content width is 96 (100 - 4 for "│ " and " │")
			lineLen := len(line)
			content := line
			if lineLen > 96 {
				content = line[:96]
			}
			padding := ""
			if len(content) < 96 {
				padding = strings.Repeat(" ", 96-len(content))
			}
			r.output.WriteString(color.New(color.FgCyan).Sprint("│ "))
			r.output.WriteString(content + padding)
			r.output.WriteString(color.New(color.FgCyan).Sprint(" │\n"))
		}
		return
	}
	
	// Clean up whitespace for normal text
	text = strings.TrimSpace(text)
	if text == "" {
		// Even if empty, this text node might have had whitespace
		// Mark that we might need space before next text
		r.needsSpace = true
		return
	}
	
	// Normalize multiple spaces to single space
	text = strings.Join(strings.Fields(text), " ")
	
	// Add space before this text if needed (not first text, and previous ended without space)
	if r.needsSpace && r.lastWasText {
		text = " " + text
	}

	// Apply styling based on parent element
	styledText := r.applyStyle(n, text)
	
	// Write with wrapping
	r.writeText(styledText)
	
	r.lastWasText = true
	r.needsSpace = true
}

func (r *Renderer) applyStyle(n *html.Node, text string) string {
	// Check parent elements for styling
	parent := n.Parent
	
	isBold := false
	isItalic := false
	isCode := false
	isHeading := ""
	isLink := false

	for parent != nil {
		switch parent.Data {
		case "strong", "b":
			isBold = true
		case "em", "i":
			isItalic = true
		case "code":
			if !r.inPre {
				isCode = true
			}
		case "h1", "h2", "h3", "h4", "h5", "h6":
			isHeading = parent.Data
		case "a":
			isLink = true
		}
		parent = parent.Parent
	}

	// Apply styles
	if isCode {
		return color.New(color.BgBlack, color.FgGreen).Sprint(" " + text + " ")
	}

	if isLink {
		return color.New(color.FgBlue, color.Underline).Sprint(text)
	}

	switch isHeading {
	case "h1":
		return color.New(color.FgMagenta, color.Bold).Sprint(text)
	case "h2":
		return color.New(color.FgCyan, color.Bold).Sprint(text)
	case "h3":
		return color.New(color.FgBlue, color.Bold).Sprint(text)
	case "h4":
		return color.New(color.FgYellow, color.Bold).Sprint(text)
	case "h5":
		return color.New(color.FgGreen, color.Bold).Sprint(text)
	case "h6":
		return color.New(color.FgWhite, color.Bold).Sprint(text)
	}

	if isBold && isItalic {
		return color.New(color.Bold, color.Italic).Sprint(text)
	} else if isBold {
		return color.New(color.Bold).Sprint(text)
	} else if isItalic {
		return color.New(color.Italic).Sprint(text)
	}

	return text
}

func (r *Renderer) indent() string {
	return strings.Repeat("  ", r.indentLevel)
}

// flushLine writes the current line buffer to output and resets it
func (r *Renderer) flushLine() {
	if r.currentLine.Len() > 0 {
		line := r.currentLine.String()
		
		// For headings, add closing border and padding
		if r.inHeading == "h1" {
			// Calculate padding needed (96 chars content max in h1 box)
			visualLen := visualLength(line)
			padding := ""
			if visualLen < 96 {
				padding = strings.Repeat(" ", 96-visualLen)
			}
			r.output.WriteString(line + padding)
			r.output.WriteString(color.New(color.FgMagenta, color.Bold).Sprint(" ║"))
		} else if r.inHeading == "h2" {
			// Calculate padding needed (96 chars content max in h2 box)
			visualLen := visualLength(line)
			padding := ""
			if visualLen < 96 {
				padding = strings.Repeat(" ", 96-visualLen)
			}
			r.output.WriteString(line + padding)
			r.output.WriteString(color.New(color.FgCyan, color.Bold).Sprint(" │"))
		} else {
			r.output.WriteString(line)
		}
		
		r.currentLine.Reset()
		r.lineWidth = 0
	}
}

// writeRaw writes directly to output, bypassing line wrapping (for structural elements)
func (r *Renderer) writeRaw(s string) {
	r.flushLine()
	r.output.WriteString(s)
	r.lastWasText = false
	r.needsSpace = false
}

// writeText adds text with line wrapping
func (r *Renderer) writeText(text string) {
	// Split text into words
	words := strings.Fields(text)
	
	// Adjust max width for headings (need space for borders)
	effectiveMaxWidth := r.maxWidth
	if r.inHeading == "h1" || r.inHeading == "h2" {
		effectiveMaxWidth = 96 // 100 - 4 for "║ " and " ║"
	}
	
	for i, word := range words {
		// Strip ANSI codes to calculate actual width
		wordWidth := visualLength(word)
		
		// Add space before word if not first word on line
		spaceNeeded := 0
		if r.lineWidth > 0 {
			spaceNeeded = 1
		}
		
		// Check if we need to wrap
		if r.lineWidth > 0 && r.lineWidth+spaceNeeded+wordWidth > effectiveMaxWidth {
			// Flush current line and start new one
			r.flushLine()
			
			// Add line break
			r.output.WriteString("\n")
			
			// For headings, restart with border
			if r.inHeading == "h1" {
				r.output.WriteString(color.New(color.FgMagenta, color.Bold).Sprint("║ "))
			} else if r.inHeading == "h2" {
				r.output.WriteString(color.New(color.FgCyan, color.Bold).Sprint("│ "))
			}
			
			r.lineWidth = 0
			spaceNeeded = 0
		}
		
		// Add space if needed
		if spaceNeeded > 0 {
			r.currentLine.WriteString(" ")
			r.lineWidth++
		}
		
		// Add word
		r.currentLine.WriteString(word)
		r.lineWidth += wordWidth
		
		// Add space between words within the same text node
		if i < len(words)-1 {
			// Space will be added before next word
		}
	}
}

// visualLength calculates the visible length of a string, ignoring ANSI escape codes
func visualLength(s string) int {
	// Simple ANSI escape sequence removal
	inEscape := false
	length := 0
	
	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if s[i] == 'm' {
				inEscape = false
			}
			continue
		}
		length++
	}
	
	return length
}

func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func shouldSkipText(n *html.Node) bool {
	parent := n.Parent
	for parent != nil {
		switch parent.Data {
		case "head", "script", "style":
			return true
		}
		parent = parent.Parent
	}
	return false
}

func skipChildren(n *html.Node) {
	// Remove all children
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		n.RemoveChild(c)
		c = next
	}
}
