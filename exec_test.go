package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExec(t *testing.T) {
	t.Parallel()
	marker := filepath.Join(t.TempDir(), "ran")
	s := NewExecService(ExecOptions{Scripts: map[string]CmdOptions{
		"touch": {Command: []string{"touch", marker}, Timeout: 5 * time.Second},
	}})

	for id, want := range map[string]int{"unknown": http.StatusBadRequest, "touch": http.StatusOK} {
		rec := httptest.NewRecorder()
		s.handleExec(rec, httptest.NewRequest(http.MethodGet, "/exec/"+id, nil))
		if rec.Code != want {
			t.Errorf("/exec/%s: status %d, want %d", id, rec.Code, want)
		}
	}

	// the script runs in a goroutine
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("script did not run")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
