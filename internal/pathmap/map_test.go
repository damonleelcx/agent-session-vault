package pathmap

import "testing"

func TestStructuredPathChangesAndTextDoesNot(t *testing.T) {
	cwd, text := Apply(`D:\repos\app`, `see D:\repos\app in the sentence`, map[string]string{`D:\repos`: `/work`})
	if cwd != `/work\app` && cwd != `/work/app` {
		t.Fatalf("cwd %q", cwd)
	}
	if text != `see D:\repos\app in the sentence` {
		t.Fatalf("text changed: %q", text)
	}
}
