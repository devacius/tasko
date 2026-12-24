package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLifecycle(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(p, []byte(`[{"id":1,"name":"Legacy","status":"TODO"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(args ...string) any {
		t.Helper()
		v, err := run(p, args)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for i := 0; i < 9; i++ {
		call("add", "Demo")
	}
	if _, err := run(p, []string{"add", "Extra"}); err == nil {
		t.Fatal("cap ignored")
	}
	call("complete", "1")
	call("add", "New")
	if _, err := run(p, []string{"change_status", "1", "TODO"}); err == nil {
		t.Fatal("reopen above cap")
	}
	call("delete", "3")
	call("delete", "11")
	if call("add", "Last").(Task).ID != 12 {
		t.Fatal("ID reused")
	}
	if call("list").([]Task)[2].ID != 4 {
		t.Fatal("renumbered")
	}
	if len(call("today").([]Task)) != 9 {
		t.Fatal("today filter")
	}
	if _, err := run(p, []string{"change_status", "1", "bogus"}); err == nil {
		t.Fatal("accepted invalid state")
	}
}
func TestCorruptionAndFailure(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tasks.json")
	for _, data := range []string{"{", "null", "", `[{"id":1},{"id":1}]`} {
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := run(p, []string{"add", "Demo"}); err == nil {
			t.Fatal("corruption ignored")
		}
		got, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(got, []byte(data)) {
			t.Fatal("changed corrupt data")
		}
	}
	if save(filepath.Dir(p), State{}) == nil {
		t.Fatal("failed rename reported success")
	}
}
