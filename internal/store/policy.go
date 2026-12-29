package store

import (
	"os"
	"path/filepath"

	policyv2 "github.com/juanfont/headscale/hscontrol/policy/v2"
	"tailscale.com/atomicfile"
)

func (s *Store) ReadPolicy() (string, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "policy.hujson"))
	return string(data), err
}

func (s *Store) WritePolicy(data string) error {
	if err := policyv2.CheckPolicy([]byte(data)); err != nil {
		return err
	}

	return atomicfile.WriteFile(filepath.Join(s.dir, "policy.hujson"), []byte(Format(data)), 0o600)
}
