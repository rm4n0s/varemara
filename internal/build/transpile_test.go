package build

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranspilePublish(t *testing.T) {
	for _, tt := range []struct{ name, tag, route string }{
		{"escape", tagTreePath, "cTree.publish."},
		{"long name", tagExportWrite, "cTree.publish."},
		{"cancel", TagStopped, "cTree.publish->goOn."},
		{"raced", tagExportChanged, "cTree.publish."},
		{"symlink", tagExportOccupied, "cTree.publish->exportDestination."},
		{"stage", tagExportStage, "cTree.publish."},
		{"inspect", tagExportInspect, "exportDestination."},
		{"rename", tagExportPublish, "installExport."},
		{"cleanup", tagExportCleanup, "discardExport."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, "project")
			tree := cTree{files: map[string]string{"a.c": "body"}}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var err error
			switch tt.name {
			case "escape":
				tree.files["nested/../../escaped"] = "bad"
			case "long name":
				tree.files[strings.Repeat("x", 280)] = "bad"
			case "cancel":
				cancel()
			case "raced":
				if err := os.Mkdir(dest, 0700); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(t.TempDir(), dest); err != nil {
					t.Fatal(err)
				}
			case "stage":
				dest = filepath.Join(dest, "missing", "out")
			case "inspect":
				_, err = exportDestination(dest + "\x00")
			case "rename":
				err = installExport(filepath.Join(root, "missing"), dest, false)
			case "cleanup":
				err = discardExport(dest + "\x00")
			}
			if err == nil {
				err = tree.publish(ctx, dest, nil)
			}
			wantError(t, err, tt.tag, tt.route+tt.tag)
			entries, err := os.ReadDir(root)
			if err != nil {
				t.Fatal(err)
			}
			if tt.name == "raced" || tt.name == "symlink" {
				if len(entries) != 1 || entries[0].Name() != "project" || (tt.name == "symlink") != (entries[0].Type()&os.ModeSymlink != 0) {
					t.Fatalf("destination changed: %v", entries)
				}
			} else if len(entries) != 0 {
				t.Fatalf("files left: %v", entries)
			}
		})
	}
}

func TestTranspileAndroid(t *testing.T) {
	dir := t.TempDir()
	res, err := Transpile(Options{Dir: "../../testdata/run/3.4-hello", Output: dir, Target: "android/arm64", AndroidAPI: 31}, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Diags.Len() > 0 {
		t.Fatal(diagnostics(t, res.Set, res.Diags))
	}
	for file, want := range map[string]string{"CMakeLists.txt": "ANDROID_PLATFORM android-31", "sources.json": `"androidAPI": 31`} {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || !strings.Contains(string(b), want) {
			t.Fatalf("%s missing %s: %v", file, want, err)
		}
	}
}
