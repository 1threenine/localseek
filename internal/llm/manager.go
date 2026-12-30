package llm

import (
	"fmt"
	"net/http"
	"os/exec"
	"time"
)

type Manager struct {
	cmd     *exec.Cmd
	Port    int
	BinPath string
	Model   string
}

func New(binPath, model string) *Manager {
	return &Manager{BinPath: binPath, Model: model, Port: 8080}
}

func (m *Manager) Start() error {
	m.cmd = exec.Command(m.BinPath, "-m", m.Model,
		"--port", fmt.Sprint(m.Port), "--host", "127.0.0.1")
	if err := m.cmd.Start(); err != nil {
		return fmt.Errorf("start llama-server: %w", err)
	}
	return m.waitHealthy()
}

func (m *Manager) waitHealthy() error {
	url := fmt.Sprintf("http://127.0.0.1:%d/health", m.Port)
	for i := 0; i < 60; i++ {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("llama-server did not become healthy in 60s")
}

func (m *Manager) Stop() error {
	if m.cmd == nil || m.cmd.Process == nil {
		return nil
	}
	return m.cmd.Process.Kill()
}
