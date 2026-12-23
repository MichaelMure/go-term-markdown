package markdown

import (
	"regexp"
	"strings"

	"github.com/fatih/color"
)

var (
	// we need a bunch of escape code for manual formatting
	boldOn = "\x1b[1m"
	// boldOff       = "\x1b[21m" --> use resetAll + snapshot with bold off instead
	italicOn      = "\x1b[3m"
	italicOff     = "\x1b[23m"
	crossedOutOn  = "\x1b[9m"
	crossedOutOff = "\x1b[29m"
	greenOn       = "\x1b[32m"

	resetAll = "\x1b[0m"
	colorOff = "\x1b[39m"

	Green        = color.New(color.FgGreen).SprintFunc()
	HiGreen      = color.New(color.FgHiGreen).SprintFunc()
	GreenBold    = color.New(color.FgGreen, color.Bold).SprintFunc()
	Blue         = color.New(color.FgBlue).SprintFunc()
	BlueBgItalic = color.New(color.BgBlue, color.Italic).SprintFunc()
	Red          = color.New(color.FgRed).SprintFunc()
)

// escape sequences that a terminal would interpret
var ansiSequence = regexp.MustCompile("\x1b(?:\\[[0-9;:?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\))")

// stripANSI removes terminal escape sequences from content, so that
// markdown text can not alter the terminal display
func stripANSI(s string) string {
	s = ansiSequence.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, "\x1b", "")
}
