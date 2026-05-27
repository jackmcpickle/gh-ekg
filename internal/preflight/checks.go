package preflight

import (
	"fmt"
	"os/exec"
)

type Runner interface {
	LookPath(name string) error
	Run(name string, args ...string) ([]byte, error)
}

type ExecRunner struct{}

func (ExecRunner) LookPath(name string) error {
	_, err := exec.LookPath(name)
	return err
}

func (ExecRunner) Run(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

func CheckGHInstalled(r Runner) error {
	if err := r.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found — install from https://cli.github.com")
	}
	return nil
}

func CheckGHAuth(r Runner) error {
	if _, err := r.Run("gh", "auth", "status"); err != nil {
		return fmt.Errorf("not authenticated — run: gh auth login")
	}
	return nil
}
