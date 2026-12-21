package manager

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPicSourcePathProjection(t *testing.T) {
	raw := []byte(`{"elementType":1,"elementId":"x","picElement":{"fileName":"A.jpg","fileSize":"100","picWidth":10,"picHeight":10,"sourcePath":"E:/x/A.jpg"}}`)
	var el ntElement
	if err := json.Unmarshal(raw, &el); err != nil {
		t.Fatal(err)
	}
	if el.Pic == nil {
		t.Fatal("pic nil")
	}
	e, ok := elementOf(el)
	if !ok {
		t.Fatal("elementOf false")
	}
	if e.FileID != "" {
		t.Fatalf("FileID=%q want empty for a missing file", e.FileID)
	}
	if e.Summary != "[image 100B]" {
		t.Fatalf("Summary=%q want size fallback", e.Summary)
	}
}

func TestPicSourcePathKeptWhenExists(t *testing.T) {
	existing := "pic_proj_existing_test_file.jpg"
	if err := os.WriteFile(existing, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(existing)

	raw := []byte("{\"elementType\":1,\"elementId\":\"x\",\"picElement\":{\"fileName\":\"A.jpg\",\"fileSize\":\"55\",\"sourcePath\":\"" + existing + "\"}}")
	var el ntElement
	if err := json.Unmarshal(raw, &el); err != nil {
		t.Fatal(err)
	}
	e, ok := elementOf(el)
	if !ok {
		t.Fatal("elementOf false")
	}
	if e.FileID != existing {
		t.Fatalf("existing path must be kept, got %q", e.FileID)
	}
}

func TestRelativeMediaPathResolved(t *testing.T) {
	// The payload carries Windows separators ("data\\Pic\\..."), and
	// resolveMediaPath only strips that prefix; on a non-Windows host the rest
	// stays one literal filename, so the case cannot pass there by design.
	if runtime.GOOS != "windows" {
		t.Skip("relative media paths use Windows separators")
	}
	base := t.TempDir()
	ntRoot := filepath.Join(base, "user-1", "nt_qq", "nt_data")
	if err := os.MkdirAll(filepath.Join(ntRoot, "Pic", "2026-11", "Ori"), 0755); err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(ntRoot, "Pic", "2026-11", "Ori", "rel.jpg")
	if err := os.WriteFile(img, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	setNTDataRoot(ntRoot)
	defer setNTDataRoot("")

	rel := "data\\Pic\\2026-11\\Ori\\rel.jpg"
	if fileMissing(rel) {
		t.Fatalf("relative path %q should resolve to the existing file", rel)
	}
	if fileMissing(img) {
		t.Fatal("absolute path must still work")
	}
	if !fileMissing(filepath.Join(ntRoot, "nope.jpg")) {
		t.Fatal("missing file must be reported")
	}
}
