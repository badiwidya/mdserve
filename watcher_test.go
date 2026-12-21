package main

import (
	"os"
	"testing"
	"time"
)

func TestWatchFile(t *testing.T) {
	t.Chdir(t.TempDir())
	const file = "page.md"
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(file, "initial")
	changes := make(chan string, 4)
	watcher, err := watchFile(file, func() {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Error(err)
			return
		}
		changes <- string(data)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = watcher.Close() }()

	expect := func(want string) {
		t.Helper()
		select {
		case got := <-changes:
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for %q", want)
		}
	}

	write("edit.tmp", "replacement")
	select {
	case <-changes:
		t.Fatal("unrelated file triggered reload")
	case <-time.After(350 * time.Millisecond):
	}
	if err := os.Rename("edit.tmp", file); err != nil {
		t.Fatal(err)
	}
	expect("replacement")

	write(file, "intermediate")
	time.Sleep(100 * time.Millisecond)
	write(file, "latest")
	expect("latest")

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	write(file, "recreated")
	expect("recreated")
}
