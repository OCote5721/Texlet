// Package tex prepares and runs the first typesetting pass for trusted drafts.
// It is not a sandbox. Imported documents must never trigger it automatically.
package tex

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Source contains only typesetting input. The executable is configured separately.
type Source struct {
	Preamble, Body string
	Mode           string // Display, Inline, Align or Text, after any automatic selection
	Color          string // #RRGGBB, empty for the document default
}

type document struct {
	text                            string
	preambleEnd, bodyStart, bodyEnd int
}

func lines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(strings.ReplaceAll(s, "\r", "\n"), "\n")
}

const (
	paperWidthBP  = 2400
	paperHeightBP = 792
)

func prepare(s Source) (document, error) {
	if strings.TrimSpace(s.Body) == "" {
		return document{}, errors.New("公式正文为空")
	}
	// XeTeX uses pdfpageheight for savepos, while xdvipdfmx reads papersize.
	// Keep both on the same coordinate system even for an A4 document class.
	sheet := fmt.Sprintf(`\pdfpagewidth=%[1]dbp\pdfpageheight=%[2]dbp\relax\special{papersize=%[1]dbp,%[2]dbp}%%`, paperWidthBP, paperHeightBP)
	content := lines(s.Preamble)
	d := document{preambleEnd: len(content)}
	content = append(content, `\pagestyle{empty}`, `\begin{document}`,
		`\typeout{TEXLET-SIZE=\csname f@size\endcsname}`,
		sheet)
	if s.Color != "" && s.Color != "#000000" {
		if len(s.Color) != 7 || s.Color[0] != '#' {
			return document{}, errors.New("颜色应为 #RRGGBB")
		}
		rgb, err := strconv.ParseUint(s.Color[1:], 16, 24)
		if err != nil {
			return document{}, errors.New("颜色应为 #RRGGBB")
		}
		content = append(content, fmt.Sprintf(`\color[rgb]{%.5f,%.5f,%.5f}%%`,
			float64(rgb>>16)/255, float64((rgb>>8)&255)/255, float64(rgb&255)/255))
	}
	var end string
	switch s.Mode {
	case "Inline", "Display":
		// Measure the end of the unbroken line in scaled points at shipout.
		start := `\leavevmode\hbox{$`
		if s.Mode == "Display" {
			start += `\displaystyle`
		}
		content = append(content, start+"%")
		end = `$}\pdfsavepos\write16{TEXLET-POS=\the\pdflastxpos,\the\pdflastypos}`
	case "Align":
		content = append(content, `\begin{align*}`)
		end = `\end{align*}`
	case "Text":
	default:
		return document{}, fmt.Errorf("不支持的排版模式 %q", s.Mode)
	}
	d.bodyStart = len(content) + 1
	// Avoid introducing a paragraph in math mode when a pasted formula
	// starts or ends with blank lines. Keep the editor's line numbering.
	body := lines(s.Body)
	if s.Mode != "Text" {
		for i := 0; i < len(body) && strings.TrimSpace(body[i]) == ""; i++ {
			body[i] = "%"
		}
		for i := len(body) - 1; i >= 0 && strings.TrimSpace(body[i]) == ""; i-- {
			body[i] = "%"
		}
	}
	content = append(content, body...)
	d.bodyEnd = len(content)
	if end != "" {
		content = append(content, end)
	}
	d.text = strings.Join(append(content, `\end{document}`, ""), "\n")
	return d, nil
}

// Diagnostic preserves external package errors without assigning them to an editor.
type Diagnostic struct {
	Section string
	Line    int
	Message string
}

func (e *Diagnostic) Error() string {
	return fmt.Sprintf("%s 第 %d 行 · %s", e.Section, e.Line, e.Message)
}

var location = regexp.MustCompile(`(?m)^(?:\.[/\\])?formula\.tex:([0-9]+): (.+)$`)

func (d document) diagnostic(log string) *Diagnostic {
	m := location.FindStringSubmatch(log)
	if m == nil {
		return nil
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 {
		return nil
	}
	e := &Diagnostic{"生成文档", n, strings.TrimSpace(m[2])}
	switch {
	case n <= d.preambleEnd:
		e.Section = "导言区"
	case n >= d.bodyStart && n <= d.bodyEnd:
		e.Section = "正文"
		e.Line = n - d.bodyStart + 1
	}
	return e
}
