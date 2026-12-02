package configs

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// The built-in config is used by everyone who runs tweed without their own
// config, so it must not set anyone's personal git identity.
func TestDefaultHasNoGitIdentity(t *testing.T) {
	fmt.Println(string(Default))
	sc := bufio.NewScanner(bytes.NewReader(Default))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text()) // Text() gives line by line
		if strings.HasPrefix(line, "#") {
			continue // commented out line is ok
		}

		if strings.Contains(line, "user.name") || strings.Contains(line, "user.email") {
			t.Errorf("configs/tweed.yaml: %d sets a git identity: %s", n, line)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}
