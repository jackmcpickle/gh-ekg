package logparse

import (
	"archive/zip"
	"bytes"
	"testing"
)

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseZip_ValidZip(t *testing.T) {
	data := makeZip(t, map[string]string{
		"build/1_Checkout.txt": "checkout log",
		"build/2_Build.txt":    "build log",
		"test/1_Run.txt":       "test log",
	})
	rl, err := ParseZip(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(rl.Jobs) != 2 {
		t.Fatalf("want 2 jobs, got %d", len(rl.Jobs))
	}
	if len(rl.Jobs["build"]) != 2 {
		t.Fatalf("want 2 build steps, got %d", len(rl.Jobs["build"]))
	}
	if len(rl.Jobs["test"]) != 1 {
		t.Fatalf("want 1 test step, got %d", len(rl.Jobs["test"]))
	}
	if rl.Jobs["build"][1] != "checkout log" {
		t.Fatalf("wrong build step 1: %q", rl.Jobs["build"][1])
	}
	if rl.Jobs["build"][2] != "build log" {
		t.Fatalf("wrong build step 2: %q", rl.Jobs["build"][2])
	}
	if rl.Jobs["test"][1] != "test log" {
		t.Fatalf("wrong test step 1: %q", rl.Jobs["test"][1])
	}
}

func TestParseZip_EmptyZip(t *testing.T) {
	data := makeZip(t, map[string]string{})
	rl, err := ParseZip(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(rl.Jobs) != 0 {
		t.Fatalf("want 0 jobs, got %d", len(rl.Jobs))
	}
}

func TestParseZip_InvalidZip(t *testing.T) {
	_, err := ParseZip([]byte("not a zip"))
	if err == nil {
		t.Fatal("expected error for invalid zip")
	}
}

func TestEncodeDecode_Roundtrip(t *testing.T) {
	rl := &RunLogs{Jobs: map[string]map[int]string{
		"build": {1: "log1", 2: "log2"},
		"test":  {1: "tlog"},
	}}
	data, err := rl.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.Jobs["build"][1] != "log1" || got.Jobs["build"][2] != "log2" || got.Jobs["test"][1] != "tlog" {
		t.Fatalf("roundtrip mismatch: %+v", got.Jobs)
	}
}

func TestStepLog_Found(t *testing.T) {
	rl := &RunLogs{Jobs: map[string]map[int]string{
		"build": {1: "found"},
	}}
	text, ok := rl.StepLog("build", 1)
	if !ok || text != "found" {
		t.Fatalf("want (found, true), got (%q, %v)", text, ok)
	}
}

func TestStepLog_NotFound(t *testing.T) {
	rl := &RunLogs{Jobs: map[string]map[int]string{
		"build": {1: "x"},
	}}
	text, ok := rl.StepLog("nope", 1)
	if ok || text != "" {
		t.Fatalf("want ('', false), got (%q, %v)", text, ok)
	}
	text, ok = rl.StepLog("build", 99)
	if ok || text != "" {
		t.Fatalf("want ('', false), got (%q, %v)", text, ok)
	}
}
