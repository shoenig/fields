package command

import (
	"bytes"
	"strings"
	"testing"

	"cattlecloud.net/go/babycli"
	"github.com/shoenig/test/must"
)

func Test_Invoke_basic(t *testing.T) {
	io := inOut{
		stdIn:  strings.NewReader("a b c d e f"),
		stdOut: &bytes.Buffer{},
		stdErr: &bytes.Buffer{},
	}

	code := runWithIO([]string{"2:4,1"}, io)
	must.Eq(t, babycli.Success, code)
	must.Eq(t, "b c d a\n", io.stdOut.(*bytes.Buffer).String())
}

func Test_Invoke_invalid_columns(t *testing.T) {
	io := inOut{
		stdIn:  strings.NewReader("a b c d e f"),
		stdOut: &bytes.Buffer{},
		stdErr: &bytes.Buffer{},
	}

	code := runWithIO([]string{"huh"}, io)
	must.Eq(t, babycli.Failure, code)
}

func Test_Invoke_no_args(t *testing.T) {
	io := inOut{
		stdIn:  strings.NewReader(""),
		stdOut: &bytes.Buffer{},
		stdErr: &bytes.Buffer{},
	}

	code := runWithIO([]string{}, io)
	must.Eq(t, babycli.Success, code)
}

func Test_Invoke_lines(t *testing.T) {
	const input = "a 1\nb 2\nc 3\nd 4\ne 5"
	tests := []struct {
		flags string
		want  string
	}{
		{"--skip 2", "3\n4\n5\n"},
		{"--limit 2", "1\n2\n"},
		{"--skip-last 2", "1\n2\n3\n"},
		{"--tail 2", "4\n5\n"},
		{"--skip 1 --limit 3 --skip-last 1 --tail 1", "3\n"},
		{"--tail 2 --skip-last 1", "3\n4\n"},
		{"--skip 9", ""},
		{"--skip-last 9", ""},
		{"--tail 9", "1\n2\n3\n4\n5\n"},
		{"--skip 0 --skip-last 0", "1\n2\n3\n4\n5\n"},
		{"--tail 0", ""},
		{"--limit 0", ""},
	}

	for _, tc := range tests {
		t.Run(tc.flags, func(t *testing.T) {
			var out bytes.Buffer
			io := inOut{stdIn: strings.NewReader(input), stdOut: &out, stdErr: &bytes.Buffer{}}
			code := runWithIO(append(strings.Fields(tc.flags), "2"), io)
			must.Eq(t, babycli.Success, code)
			must.Eq(t, tc.want, out.String())
		})
	}
}

func Test_Invoke_linesBeforeColumns(t *testing.T) {
	var out bytes.Buffer
	io := inOut{
		stdIn:  strings.NewReader("header\n\nx 1\ntrailer\n"),
		stdOut: &out,
		stdErr: &bytes.Buffer{},
	}
	code := runWithIO([]string{"--skip", "1", "--limit", "2", "--", "-1"}, io)
	must.Eq(t, babycli.Success, code)
	must.Eq(t, "1\n", out.String())
}
