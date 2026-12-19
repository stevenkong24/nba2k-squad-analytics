package vision

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
)

// tesseract runs the local OCR program of that name. An empty path means it is not installed.
type tesseract struct{ path string }

func findTesseract() tesseract {
	path, err := exec.LookPath("tesseract")
	if err != nil {
		return tesseract{}
	}
	return tesseract{path}
}

func (t tesseract) version(ctx context.Context) string {
	out, err := exec.CommandContext(ctx, t.path, "--version").Output()
	if err != nil {
		return "unknown"
	}
	first, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(strings.TrimPrefix(first, "tesseract"))
}

// line reads a cell as one line of text and returns the program's own lowest score, from 0 to 100.
func (t tesseract) line(ctx context.Context, c cell) (text string, score float64, err error) {
	var in, out, problem bytes.Buffer
	if err := png.Encode(&in, c.img); err != nil {
		return "", 0, fmt.Errorf("encode cell: %w", err)
	}
	cmd := exec.CommandContext(ctx, t.path, "-", "-", "--psm", "7", "-l", "eng", "-c", "tessedit_create_tsv=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, &out, &problem
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		first, _, _ := strings.Cut(strings.TrimSpace(problem.String()), "\n")
		return "", 0, fmt.Errorf("%w %s", err, first)
	}
	var words []string
	score = 100
	for row := range strings.Lines(out.String()) {
		// level, page, block, paragraph, line, word, left, top, width, height, confidence, text
		f := strings.Split(strings.TrimRight(row, "\r\n"), "\t")
		if len(f) != 12 || f[0] != "5" || strings.TrimSpace(f[11]) == "" {
			continue
		}
		s, err := strconv.ParseFloat(f[10], 64)
		if err != nil {
			return "", 0, fmt.Errorf("unexpected Tesseract output: %q", row)
		}
		words = append(words, f[11])
		if strings.ContainsFunc(f[11], isWord) { // separators score badly and do not matter
			score = min(score, s)
		}
	}
	return strings.Join(words, " "), score, nil
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
