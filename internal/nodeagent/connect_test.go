package nodeagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveCredentialsUsesPrivatePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "linuxverse")
	if err := os.MkdirAll(dir, 0o755); err != nil { t.Fatal(err) }
	path := filepath.Join(dir, "node.json")
	want := credentials{APIURL:"https://example.invalid", NodeID:"node-123", Token:"secret-value"}
	if err := saveCredentials(path, want); err != nil { t.Fatal(err) }

	fileInfo, err := os.Stat(path)
	if err != nil { t.Fatal(err) }
	if got := fileInfo.Mode().Perm(); got != 0o600 { t.Fatalf("credential file mode = %o, want 600", got) }
	dirInfo, err := os.Stat(dir)
	if err != nil { t.Fatal(err) }
	if got := dirInfo.Mode().Perm(); got != 0o700 { t.Fatalf("credential directory mode = %o, want 700", got) }

	got, err := loadCredentials(path)
	if err != nil { t.Fatal(err) }
	if got != want { t.Fatalf("loaded credentials = %#v, want %#v", got, want) }
}
