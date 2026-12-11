package core

import (
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"
	"unicode"
)

// TocItem represents an entry in the "On this page" table of contents.
type TocItem struct {
	Level int
	ID    string
	Title string
}

// MarkdownParser converts documentation Markdown into clean HTML and extracts headings.
type MarkdownParser struct{}

// NewMarkdownParser returns a new MarkdownParser.
func NewMarkdownParser() *MarkdownParser {
	return &MarkdownParser{}
}

var (
	headingRe     = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	hrRe          = regexp.MustCompile(`^[-*_]{3,}$`)
	ulRe          = regexp.MustCompile(`^[-*+]\s+(.+)$`)
	olRe          = regexp.MustCompile(`^\d+\.\s+(.+)$`)
	tableSepRe    = regexp.MustCompile(`^\|[\s:|-]+\|$`)
	inlineCodeRe  = regexp.MustCompile("`([^`]+)`")
	imageRe       = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	linkRe        = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	boldStarRe    = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	boldUnderRe   = regexp.MustCompile(`__([^_]+)__`)
	italicStarRe  = regexp.MustCompile(`\*([^*]+)\*`)
	italicUnderRe = regexp.MustCompile(`(^|[\s(])_([^_]+)_([\s).,;:!?]|$)`)
	strikeRe      = regexp.MustCompile(`~~([^~]+)~~`)
)

// Parse converts markdown text into rendered HTML.
func (p *MarkdownParser) Parse(markdown string) template.HTML {
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(markdown, "\n")

	var out []string
	var codeBuf []string
	var blockquoteBuf []string
	var tableLines []string

	inCode := false
	codeLang := "text"
	listType := ""
	inBlockquote := false
	inTable := false

	closeList := func() {
		if listType != "" {
			out = append(out, "</"+listType+">")
			listType = ""
		}
	}

	closeBlockquote := func() {
		if !inBlockquote {
			return
		}
		if len(blockquoteBuf) > 0 {
			var inner strings.Builder
			for _, bLine := range blockquoteBuf {
				trimmed := strings.TrimSpace(bLine)
				if trimmed == "" {
					continue
				}
				inner.WriteString("<p>")
				inner.WriteString(p.inline(trimmed))
				inner.WriteString("</p>")
			}
			out = append(out, "<blockquote>"+inner.String()+"</blockquote>")
		}
		blockquoteBuf = nil
		inBlockquote = false
	}

	closeTable := func() {
		if !inTable {
			return
		}
		if len(tableLines) > 0 {
			out = append(out, p.renderTable(tableLines))
		}
		tableLines = nil
		inTable = false
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			if inCode {
				escapedLang := html.EscapeString(codeLang)
				out = append(out, fmt.Sprintf(
					`<pre data-lang="%s"><code class="language-%s">%s</code></pre>`,
					escapedLang,
					escapedLang,
					html.EscapeString(strings.Join(codeBuf, "\n")),
				))
				codeBuf = nil
				inCode = false
			} else {
				closeList()
				closeBlockquote()
				closeTable()
				lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
				if lang == "" {
					lang = "text"
				}
				codeLang = lang
				inCode = true
			}
			continue
		}

		if inCode {
			codeBuf = append(codeBuf, line)
			continue
		}

		if trimmed == "" {
			closeList()
			closeBlockquote()
			closeTable()
			continue
		}

		if m := headingRe.FindStringSubmatch(trimmed); m != nil {
			closeList()
			closeBlockquote()
			closeTable()
			level := len(m[1])
			title := strings.TrimSpace(m[2])
			id := p.Slugify(title)
			out = append(out, fmt.Sprintf(`<h%d id="%s">%s</h%d>`, level, id, p.inline(title), level))
			continue
		}

		if hrRe.MatchString(trimmed) {
			closeList()
			closeBlockquote()
			closeTable()
			out = append(out, "<hr>")
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			closeList()
			closeTable()
			inBlockquote = true
			content := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			blockquoteBuf = append(blockquoteBuf, content)
			continue
		}
		closeBlockquote()

		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") && len(trimmed) > 2 {
			closeList()
			inTable = true
			tableLines = append(tableLines, trimmed)
			continue
		}
		closeTable()

		if m := ulRe.FindStringSubmatch(trimmed); m != nil {
			if listType != "ul" {
				closeList()
				out = append(out, "<ul>")
				listType = "ul"
			}
			out = append(out, "<li>"+p.inline(m[1])+"</li>")
			continue
		}

		if m := olRe.FindStringSubmatch(trimmed); m != nil {
			if listType != "ol" {
				closeList()
				out = append(out, "<ol>")
				listType = "ol"
			}
			out = append(out, "<li>"+p.inline(m[1])+"</li>")
			continue
		}

		closeList()
		out = append(out, "<p>"+p.inline(trimmed)+"</p>")
	}

	if inCode {
		escapedLang := html.EscapeString(codeLang)
		out = append(out, fmt.Sprintf(
			`<pre data-lang="%s"><code class="language-%s">%s</code></pre>`,
			escapedLang,
			escapedLang,
			html.EscapeString(strings.Join(codeBuf, "\n")),
		))
	}

	closeTable()
	closeList()
	closeBlockquote()

	return template.HTML(strings.Join(out, "\n"))
}

// ExtractTOC extracts H2 and H3 headings outside fenced code blocks.
func (p *MarkdownParser) ExtractTOC(markdown string) []TocItem {
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(markdown, "\n")

	var toc []TocItem
	inCode := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if m := headingRe.FindStringSubmatch(trimmed); m != nil {
			lvl := len(m[1])
			if lvl == 2 || lvl == 3 {
				cleanTitle := strings.ReplaceAll(strings.TrimSpace(m[2]), "`", "")
				toc = append(toc, TocItem{
					Level: lvl,
					ID:    p.Slugify(m[2]),
					Title: cleanTitle,
				})
			}
		}
	}
	return toc
}

// Slugify converts heading text into a clean URL anchor ID.
func (p *MarkdownParser) Slugify(text string) string {
	text = strings.ReplaceAll(text, "`", "")
	text = strings.ToLower(strings.TrimSpace(text))

	var sb strings.Builder
	prevHyphen := false
	for _, r := range text {
		r = foldAccent(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
			prevHyphen = false
		} else if !prevHyphen && sb.Len() > 0 {
			sb.WriteByte('-')
			prevHyphen = true
		}
	}
	return strings.Trim(sb.String(), "-")
}

func foldAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ã', 'â', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'õ', 'ô', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	default:
		return r
	}
}

func (p *MarkdownParser) renderTable(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(`<div class="table-wrapper"><table>`)

	hasSep := len(lines) > 1 && tableSepRe.MatchString(lines[1])
	for i, line := range lines {
		if hasSep && i == 1 {
			continue
		}
		trimmed := strings.Trim(line, "| ")
		rawCells := strings.Split(trimmed, "|")
		if i == 0 {
			sb.WriteString("<thead><tr>")
		} else {
			sb.WriteString("<tr>")
		}
		tag := "td"
		if i == 0 {
			tag = "th"
		}
		for _, cell := range rawCells {
			sb.WriteString("<" + tag + ">")
			sb.WriteString(p.inline(strings.TrimSpace(cell)))
			sb.WriteString("</" + tag + ">")
		}
		sb.WriteString("</tr>")
		if i == 0 {
			sb.WriteString("</thead><tbody>")
		}
	}
	sb.WriteString("</tbody></table></div>")
	return sb.String()
}

func (p *MarkdownParser) inline(text string) string {
	// Protect inline code spans before escaping or formatting asterisks/underscores.
	var codeTokens []string
	text = inlineCodeRe.ReplaceAllStringFunc(text, func(match string) string {
		inner := match[1 : len(match)-1]
		placeholder := fmt.Sprintf("\x00CODE%d\x00", len(codeTokens))
		codeTokens = append(codeTokens, "<code>"+html.EscapeString(inner)+"</code>")
		return placeholder
	})

	text = html.EscapeString(text)
	text = imageRe.ReplaceAllString(text, `<img src="$2" alt="$1">`)
	text = linkRe.ReplaceAllString(text, `<a href="$2">$1</a>`)
	text = boldStarRe.ReplaceAllString(text, `<strong>$1</strong>`)
	text = boldUnderRe.ReplaceAllString(text, `<strong>$1</strong>`)
	text = italicStarRe.ReplaceAllString(text, `<em>$1</em>`)
	text = italicUnderRe.ReplaceAllString(text, `${1}<em>${2}</em>${3}`)
	text = strikeRe.ReplaceAllString(text, `<del>$1</del>`)

	for i, tok := range codeTokens {
		text = strings.ReplaceAll(text, fmt.Sprintf("\x00CODE%d\x00", i), tok)
	}
	return text
}
