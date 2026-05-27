package preflight

import (
	"fmt"
	"testing"
)

type mockRunner struct {
	outputs map[string][]byte
	errors  map[string]error
}

func (m *mockRunner) LookPath(name string) error {
	if err, ok := m.errors["lookpath:"+name]; ok {
		return err
	}
	return nil
}

func (m *mockRunner) Run(name string, args ...string) ([]byte, error) {
	key := name
	for _, a := range args {
		key += " " + a
	}
	if err, ok := m.errors[key]; ok {
		return nil, err
	}
	return m.outputs[key], nil
}

func TestCheckGHInstalled_Found(t *testing.T) {
	r := &mockRunner{errors: map[string]error{}}
	if err := CheckGHInstalled(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGHInstalled_NotFound(t *testing.T) {
	r := &mockRunner{errors: map[string]error{
		"lookpath:gh": fmt.Errorf("not found"),
	}}
	if err := CheckGHInstalled(r); err == nil {
		t.Fatal("expected error")
	}
}

func TestCheckGHAuth_OK(t *testing.T) {
	r := &mockRunner{
		outputs: map[string][]byte{"gh auth status": []byte("Logged in")},
		errors:  map[string]error{},
	}
	if err := CheckGHAuth(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGHAuth_NotAuthenticated(t *testing.T) {
	r := &mockRunner{
		errors: map[string]error{"gh auth status": fmt.Errorf("not logged in")},
	}
	if err := CheckGHAuth(r); err == nil {
		t.Fatal("expected error")
	}
}
