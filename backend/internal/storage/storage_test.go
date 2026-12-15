package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteUserRemovesOnlyOwnFiles(t *testing.T) {
	root := t.TempDir()
	s, err := NewLocal(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(1, "a.txt", strings.NewReader("one")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(2, "b.txt", strings.NewReader("two")); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteUser(1); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "1")); !os.IsNotExist(err) {
		t.Fatal("user 1 directory still exists")
	}
	if _, err := os.Stat(filepath.Join(root, "2")); err != nil {
		t.Fatalf("user 2 directory removed: %v", err)
	}
	if err := s.DeleteUser(1); err != nil {
		t.Fatalf("repeat delete must be idempotent: %v", err)
	}
	if err := s.DeleteUser(0); err == nil {
		t.Fatal("zero user id must be rejected")
	}
}
