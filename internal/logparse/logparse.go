package logparse

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

type RunLogs struct {
	Jobs map[string]map[int]string `json:"jobs"`
}

func ParseZip(data []byte) (*RunLogs, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	rl := &RunLogs{Jobs: make(map[string]map[int]string)}
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dir := path.Dir(f.Name)
		base := path.Base(f.Name)
		idx := strings.Index(base, "_")
		if idx < 0 {
			continue
		}
		stepNum, err := strconv.Atoi(base[:idx])
		if err != nil {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", f.Name, err)
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f.Name, err)
		}
		if rl.Jobs[dir] == nil {
			rl.Jobs[dir] = make(map[int]string)
		}
		rl.Jobs[dir][stepNum] = string(body)
	}
	return rl, nil
}

func (rl *RunLogs) Encode() ([]byte, error) {
	return json.Marshal(rl)
}

func Decode(payload []byte) (*RunLogs, error) {
	var rl RunLogs
	if err := json.Unmarshal(payload, &rl); err != nil {
		return nil, err
	}
	return &rl, nil
}

func (rl *RunLogs) StepLog(jobName string, stepNumber int) (string, bool) {
	steps, ok := rl.Jobs[jobName]
	if !ok {
		return "", false
	}
	text, ok := steps[stepNumber]
	return text, ok
}
