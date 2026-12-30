package main

import (
	"bytes"
	"testing"
)

func TestRun_SameOutputAcrossWorkerCounts(t *testing.T) {
	var outputs []string
	for _, workers := range []int{1, 2, 8} {
		var buf bytes.Buffer
		if err := run(&buf, "../../books.csv", workers, 3); err != nil {
			t.Fatalf("workers=%d: unexpected error: %v", workers, err)
		}
		outputs = append(outputs, buf.String())
	}
	for i := 1; i < len(outputs); i++ {
		if outputs[i] != outputs[0] {
			t.Errorf("output differs between worker counts:\n--- 1 ---\n%s\n--- more ---\n%s",
				outputs[0], outputs[i])
		}
	}
}

func TestRun_InvalidWorkers(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf, "../../books.csv", 0, 3); err == nil {
		t.Fatal("expected error for workers=0")
	}
}

func TestRun_MissingFile(t *testing.T) {
	var buf bytes.Buffer
	if err := run(&buf, "does-not-exist.csv", 4, 3); err == nil {
		t.Fatal("expected error for missing file")
	}
}
