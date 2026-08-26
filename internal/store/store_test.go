package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st, err := NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save("a.bin", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	got, err := st.Load("a.bin")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("got %q", got)
	}
}

func TestLoadMissingKey(t *testing.T) {
	st, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Load("missing"); !os.IsNotExist(err) {
		t.Fatalf("expected not-exist error, got %v", err)
	}
}

func TestSaveJSONLoadJSON(t *testing.T) {
	st, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	type pair struct {
		Name string
		Size int
	}
	want := pair{Name: "c1", Size: 7}
	if err := SaveJSON(st, "pair", want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := LoadJSON[pair](st, "pair")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got != want {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
}

func TestLoadFloatMissing(t *testing.T) {
	st, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := LoadFloat(st, "none")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestStoreDirIsCreated(t *testing.T) {
	base := filepath.Join(t.TempDir(), "nested", "data")
	st, err := NewFileStore(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(st.Dir()); err != nil {
		t.Fatal(err)
	}
}
