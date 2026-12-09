package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestConcurrentWritesSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	s, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 1; i <= 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if err := s.subscribe(int64(id)); err != nil {
				t.Error(err)
			}
			if err := s.record(PushMessage{Text: fmt.Sprint(id)}); err != nil {
				t.Error(err)
			}
			_ = s.history()
			_ = s.recipients()
		}(i)
	}
	wg.Wait()
	s, err = openStore(dir)
	if err != nil || len(s.history()) != 16 || len(s.recipients()) != 16 {
		t.Fatal("restart lost data", err)
	}
}
func TestPersistenceErrors(t *testing.T) {
	dir := t.TempDir()
	s, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "users.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if s.subscribe(123) == nil || len(s.recipients()) != 0 {
		t.Fatal("accepted failed subscription")
	}
	if err := os.WriteFile(filepath.Join(dir, "history.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openStore(dir); err == nil {
		t.Fatal("accepted invalid persisted data")
	}
}
