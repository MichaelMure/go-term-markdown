package markdown

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRender(t *testing.T) {
	color.NoColor = false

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

			output := Render(string(source), 40, 4)

			assert.Equal(t, string(expected), string(output))
		})

		return nil
	})

	require.NoError(t, err)
}

func Test__DoRender(t *testing.T) {
	// This is not a real test, it's here to create the output testdata.
	// uncomment to generate a new test case
	t.SkipNow()

	color.NoColor = false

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

		output := Render(string(source), 40, 4)

		err = os.WriteFile(path.Join(resultpath, name+".txt"), output, 0666)
		require.NoError(t, err)

		return nil
	})

	require.NoError(t, err)
}

func TestRenderNegativeLineWidth(t *testing.T) {
	const source = "# Heading\n\nSome words in a paragraph.\n\n---\n"
	out := string(Render(source, -1, 0))
	assert.Equal(t, string(Render(source, 80, 0)), out)
	assert.Contains(t, out, "Heading")
	assert.Contains(t, out, "Some words in a paragraph.")
}
