package archtest

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../.."

var skipDirs = map[string]bool{".git": true, "node_modules": true, "dist": true, "icon/svg": true}

// load reads the repo's files by directory.
func load(t *testing.T) map[string]map[string][]byte {
	t.Helper()
	dirs := map[string]map[string][]byte{}
	// A tier's package that is gone still gets a subtest.
	for dir := range tiers {
		dirs[dir] = map[string][]byte{}
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if skipDirs[rel] || skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dir := path.Dir(rel)
		if dirs[dir] == nil {
			dirs[dir] = map[string][]byte{}
		}
		dirs[dir][rel] = src
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dirs
}

// TestRepo runs one package with -run 'TestRepo/^button$'.
func TestRepo(t *testing.T) {
	dirs, packages, files := load(t), 0, 0
	for _, dir := range sortedKeys(dirs) {
		t.Run(dir, func(t *testing.T) {
			packages++
			byFile := map[string][]finding{}
			for _, f := range checkDir(dir, dirs[dir]) {
				byFile[f.file] = append(byFile[f.file], f)
			}
			for _, f := range byFile[""] {
				t.Errorf("%s: %s: %s", dir, f.rule, f.text)
			}
			for _, file := range sortedKeys(dirs[dir]) {
				t.Run(path.Base(file), func(t *testing.T) {
					files++
					for _, f := range byFile[file] {
						t.Errorf("%s: %s: %s", file, f.rule, f.text)
					}
				})
			}
		})
	}
	switch {
	case packages == 0:
		t.Error("read no package")
	case files == 0:
		t.Error("read no file")
	}
}

func TestTablesNeedACase(t *testing.T) {
	for _, tc := range []struct {
		pick, want string
		fails      bool
	}{
		{"^TestRepo$/^icon$", "--- PASS: TestRepo/icon/icon.go", false},
		{"^TestRepo$/^icno$", "read no package", true},
		{"^TestRepo$/^kit$/^motion.go$", "--- PASS: TestRepo/kit/motion.go", false},
		{"^TestRepo$/^kit$/^missing.go$", "read no file", true},
		{"^TestRepo$/^icno$/^motion.go$", "read no package", true},
		{"^TestRepo$/^gallery$/^demos_button", "--- PASS: TestRepo/gallery/demos_button.go", false},
		{"^TestRulesCatch$/^lock_file$", "--- PASS: TestRulesCatch/lock_file", false},
		{"^TestRulesCatch$/^same_tier$", "--- PASS: TestRulesCatch/same_tier", false},
		{"^TestRulesCatch$/^no_such_case$", "ran no case", true},
	} {
		out, err := exec.Command(os.Args[0], "-test.v", "-test.run="+tc.pick).CombinedOutput()
		if (err != nil) != tc.fails || !strings.Contains(string(out), tc.want) {
			t.Errorf("-run %s: %v, want %q in:\n%s", tc.pick, err, tc.want, out)
		}
	}
}
