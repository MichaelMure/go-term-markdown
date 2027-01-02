package markdown

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var sgrSequence = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// `fatih/color` encodes resets with extra attributes, e.g. `\x1b[0;22m`
// instead of `\x1b[0m`
func normalizeSGRResets(s string) string {
	return sgrSequence.ReplaceAllStringFunc(s, func(sequence string) string {
		params := strings.Split(sequence[2:len(sequence)-1], ";")
		if params[0] != "0" {
			return sequence
		}

		kept := []string{"0"}
		for _, param := range params[1:] {
			switch param {
			case "0", "22", "23", "24", "25", "27", "28", "29", "39", "49", "54", "55", "59", "65":
				continue
			default:
				kept = append(kept, param)
			}
		}

		return "\x1b[" + strings.Join(kept, ";") + "m"
	})
}

func TestNormalizeSGRResets(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "redundant bold and italic resets",
			input:    "\x1b[0;22mtext\x1b[0;23m",
			expected: "\x1b[0mtext\x1b[0m",
		},
		{
			name:     "repeated full reset",
			input:    "\x1b[0;0m",
			expected: "\x1b[0m",
		},
		{
			name:     "preserves styling after reset",
			input:    "\x1b[0;31mred",
			expected: "\x1b[0;31mred",
		},
		{
			name:     "removes only redundant resets",
			input:    "\x1b[0;22;31mred",
			expected: "\x1b[0;31mred",
		},
		{
			name:     "preserves styles without full reset",
			input:    "\x1b[1;32mgreen",
			expected: "\x1b[1;32mgreen",
		},
		{
			name:     "preserves plain text",
			input:    "plain text",
			expected: "plain text",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, normalizeSGRResets(test.input))
		})
	}
}

func TestRender(t *testing.T) {
	forceColor()

	sourcepath := "testdata/source/"
	resultpath := "testdata/result/"

	err := filepath.Walk(sourcepath, func(fullpath string, info os.FileInfo, err error) error {
		require.NoError(t, err)

		_, file := filepath.Split(fullpath)

		if info.IsDir() || !strings.HasSuffix(file, ".md") {
			return nil
		}

		name := strings.TrimSuffix(file, ".md")

		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(path.Join(sourcepath, name+".md"))
			require.NoError(t, err)

			expected, err := os.ReadFile(path.Join(resultpath, name+".txt"))
			require.NoError(t, err)

			var buf bytes.Buffer
			err = Render(&buf, source, 40, 4)
			require.NoError(t, err)

			assert.Equal(t, normalizeSGRResets(string(expected)), normalizeSGRResets(buf.String()))
		})

		return nil
	})

	require.NoError(t, err)
}

func Test__DoRender(t *testing.T) {
	// This is not a real test, it's here to create the output testdata.
	// uncomment to generate a new test case
	t.SkipNow()

	forceColor()

	sourcepath := "testdata/source/"
	resultpath := "testdata/result/"

	err := filepath.Walk(sourcepath, func(fullpath string, info os.FileInfo, err error) error {
		require.NoError(t, err)

		_, file := filepath.Split(fullpath)

		if info.IsDir() || !strings.HasSuffix(file, ".md") {
			return nil
		}

		name := strings.TrimSuffix(file, ".md")

		// if name != "Ordered and unordered lists" {
		// 	return nil
		// }

		source, err := os.ReadFile(path.Join(sourcepath, name+".md"))
		require.NoError(t, err)

		var buf bytes.Buffer
		err = Render(&buf, source, 40, 4)
		require.NoError(t, err)

		err = os.WriteFile(path.Join(resultpath, name+".txt"), buf.Bytes(), 0666)
		require.NoError(t, err)

		return nil
	})

	require.NoError(t, err)
}
