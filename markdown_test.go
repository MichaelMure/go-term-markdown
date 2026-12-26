package markdown

import (
	"bytes"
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

			var buf bytes.Buffer
			err = Render(&buf, source, 40, 4)
			require.NoError(t, err)

			assert.Equal(t, string(expected), buf.String())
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

		var buf bytes.Buffer
		err = Render(&buf, source, 40, 4)
		require.NoError(t, err)

		err = os.WriteFile(path.Join(resultpath, name+".txt"), buf.Bytes(), 0666)
		require.NoError(t, err)

		return nil
	})

	require.NoError(t, err)
}
