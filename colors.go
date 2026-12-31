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

	greenColor        = color.New(color.FgGreen)
	hiGreenColor      = color.New(color.FgHiGreen)
	greenBoldColor    = color.New(color.FgGreen, color.Bold)
	blueColor         = color.New(color.FgBlue)
	blueBgItalicColor = color.New(color.BgBlue, color.Italic)
	redColor          = color.New(color.FgRed)

	Green        = greenColor.SprintFunc()
	HiGreen      = hiGreenColor.SprintFunc()
	GreenBold    = greenBoldColor.SprintFunc()
	Blue         = blueColor.SprintFunc()
	BlueBgItalic = blueBgItalicColor.SprintFunc()
	Red          = redColor.SprintFunc()
)

func forceColor() {
	color.NoColor = false
	for _, c := range []*color.Color{
		greenColor,
		hiGreenColor,
		greenBoldColor,
		blueColor,
		blueBgItalicColor,
		redColor,
	} {
		c.EnableColor()
	}
}

// escape sequences that a terminal would interpret
var ansiSequence = regexp.MustCompile("\x1b(?:\\[[0-9;:?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\))")

func stripANSI(s string) string {
	s = ansiSequence.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, "\x1b", "")
}
