package body

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tedtasman/licensor/internal/command"
	"github.com/tedtasman/licensor/internal/config"
)

func Create(cmd *command.Command, cfg *config.License) error {
	pth := filepath.Join(cmd.Directory, "LICENSE.md")
	_, err := os.Stat(pth)
	// write if dne
	if os.IsNotExist(err) {
		return writeLicense(pth, cfg)
	}
	if err != nil {
		return err
	}
	// write if force
	if cmd.Flags.Contains(command.FlagForce) {
		return writeLicense(pth, cfg)
	}
	return fmt.Errorf("Cannot overwrite existing license at %s without -%s", pth, command.FlagForce)

}

func writeLicense(pth string, cfg *config.License) error {
	content, err := cfg.Body.Load()
	if err != nil {
		return err
	}
	return os.WriteFile(pth, content, 0o644)
}
