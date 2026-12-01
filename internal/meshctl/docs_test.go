package meshctl

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestReferenceListsCommands: every command in the usage text is in the
// manual's chapter "Command line (meshctl)", so the docs cannot drift
// from the code.
func TestReferenceListsCommands(t *testing.T) {
	var usage bytes.Buffer
	Main("test", nil, &bytes.Buffer{}, &usage)
	sections := map[string]string{}

	chapter, err := os.ReadFile("../../docs/manual/meshctl.md")
	if err != nil {
		t.Fatal(err)
	}
	sections["docs/manual/meshctl.md"] = string(chapter)

	word := regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	n := 0
	for _, line := range strings.Split(usage.String(), "\n") {
		if !strings.HasPrefix(line, "  ") || len(line) < 3 || line[2] < 'a' || line[2] > 'z' {
			continue
		}
		// The command ends where the description starts, after two spaces.
		spec := strings.SplitN(strings.TrimSpace(line), "  ", 2)[0]
		var cmd []string
		for _, f := range strings.Fields(spec) {
			if !word.MatchString(f) {
				break
			}
			cmd = append(cmd, f)
		}
		n++
		for name, text := range sections {
			if !strings.Contains(text, "`meshctl "+strings.Join(cmd, " ")) {
				t.Errorf("%s: no row for `meshctl %s`", name, strings.Join(cmd, " "))
			}
		}
	}
	if n < 20 {
		t.Fatalf("read %d commands from the usage text: its layout changed", n)
	}
}
