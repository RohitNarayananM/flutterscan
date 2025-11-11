package formatters

import (
	"os"
	"strings"

	"flutterscan/internal/types"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

type ColorPalette struct {
	Text       lipgloss.Color
	Subtle     lipgloss.Color
	Border     lipgloss.Color
	HeaderBg   lipgloss.Color
	HeaderText lipgloss.Color
	Error      lipgloss.Color
	Warning    lipgloss.Color
	Success    lipgloss.Color
	Info       lipgloss.Color
	Critical   lipgloss.Color
	High       lipgloss.Color
	Medium     lipgloss.Color
	Low        lipgloss.Color
	Files      lipgloss.Color
}

type TableWidths struct {
	TerminalWidth  int
	SummaryMetric  int
	SummaryCount   int
	SummaryDetails int
	FileName       int
	Location       int
	Message        int
	Fix            int
	MetadataKey    int
	MetadataValue  int
}

func GetTerminalWidth() int {
	termWidth := 120
	if width, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
		termWidth = width
	}
	return termWidth
}

func GetTableWidths() TableWidths {
	termWidth := GetTerminalWidth()

	const TABLE_WIDTH = 120
	tableWidth := TABLE_WIDTH
	if tableWidth > termWidth {
		tableWidth = termWidth
	}

	fileNameWidth := int(float64(termWidth) * 0.20)

	locationWidth := int(float64(termWidth) * 0.12)

	messageWidth := int(float64(termWidth) * 0.44)

	fixWidth := int(float64(termWidth) * 0.20)

	return TableWidths{
		TerminalWidth:  termWidth,
		SummaryMetric:  20,
		SummaryCount:   8,
		SummaryDetails: termWidth - 40,
		FileName:       fileNameWidth,
		Location:       locationWidth,
		Message:        messageWidth,
		Fix:            fixWidth,
		MetadataKey:    20,
		MetadataValue:  termWidth - 30,
	}
}

func WrapText(text string, width int) string {
	if width <= 0 {
		return text
	}

	if len(text) <= width {
		return text
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		if len(text) <= width {
			return text
		}
		return text[:width]
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		if len(word) > width {
			if currentLine.Len() > 0 {
				lines = append(lines, currentLine.String())
				currentLine.Reset()
			}

			for len(word) > width {
				lines = append(lines, word[:width])
				word = word[width:]
			}

			currentLine.WriteString(word)
			continue
		}

		if currentLine.Len()+len(word)+1 <= width {
			if currentLine.Len() > 0 {
				currentLine.WriteString(" ")
			}
			currentLine.WriteString(word)
		} else {
			if currentLine.Len() > 0 {
				lines = append(lines, currentLine.String())
				currentLine.Reset()
			}

			currentLine.WriteString(word)
		}
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return strings.Join(lines, "\n")
}

func GetFileName(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return path
}

func NormalizeSeverity(severity string) string {
	severity = strings.ToLower(severity)
	switch severity {
	case "error", "high":
		return "high"
	case "warning", "medium":
		return "medium"
	case "info", "low":
		return "low"
	default:
		return "info"
	}
}

func ExtractCommonMessage(findings []types.Finding, ruleID string) string {
	if len(findings) <= 1 {
		if len(findings) == 1 {
			return ""
		}
		return ""
	}

	messages := make([]string, len(findings))
	for i, finding := range findings {
		messages[i] = finding.Extra.Message
	}

	return findCommonPattern(messages)
}

func findCommonPattern(messages []string) string {
	if len(messages) == 0 {
		return ""
	}

	commonPrefix := messages[0]
	for _, msg := range messages[1:] {
		commonPrefix = longestCommonPrefix(commonPrefix, msg)
		if len(commonPrefix) < 10 {
			return ""
		}
	}

	if len(commonPrefix) > 10 {
		uniqueParts := make([]string, len(messages))
		for i, msg := range messages {
			if len(msg) > len(commonPrefix) {
				uniqueParts[i] = strings.TrimSpace(msg[len(commonPrefix):])
			} else {
				uniqueParts[i] = "N/A"
			}
		}
		return strings.TrimSpace(commonPrefix)
	}

	return ""
}

func longestCommonPrefix(str1, str2 string) string {
	minLen := len(str1)
	if len(str2) < minLen {
		minLen = len(str2)
	}

	for i := 0; i < minLen; i++ {
		if str1[i] != str2[i] {
			return str1[:i]
		}
	}
	return str1[:minLen]
}

func GetColorPalette() ColorPalette {
	return ColorPalette{
		Text:       lipgloss.Color("15"),
		Subtle:     lipgloss.Color("8"),
		Border:     lipgloss.Color("6"),
		HeaderBg:   lipgloss.Color("#000"),
		HeaderText: lipgloss.Color("15"),
		Error:      lipgloss.Color("9"),
		Warning:    lipgloss.Color("11"),
		Success:    lipgloss.Color("10"),
		Info:       lipgloss.Color("12"),
		Critical:   lipgloss.Color("196"),
		High:       lipgloss.Color("9"),
		Medium:     lipgloss.Color("11"),
		Low:        lipgloss.Color("10"),
		Files:      lipgloss.Color("12"),
	}
}
