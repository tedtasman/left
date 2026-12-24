package left

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/tedtasman/left/internal/target"
)

const (
	CONFIG_NAME     = "config"
	USER_CONFIG_DIR = ".config"
	USER_CONFIG_VAR = "XDG_CONFIG_HOME"
	USER_LEFT_DIR   = "left"
	LOCAL_LEFT_DIR  = ".left"
)

type Config struct {
	Header        *target.Header
	CommentStyles map[string]target.Comment
	repo          *Repo
}

func CreateLocalConfig(r *Repo, header *target.Header) (*Config, error) {
	cfg := &Config{
		CommentStyles: map[string]target.Comment{},
		Header:        header,
		repo:          r,
	}

	local, err := r.root.Create(filepath.Join(LOCAL_LEFT_DIR, CONFIG_NAME))
	if err != nil {
		return nil, err
	}
	err = local.Close()
	if err != nil {
		return nil, err
	}

	err = cfg.CommitLocal()
	if err != nil {
		return nil, err
	}

	return cfg, cfg.getUserConfig()
}

func LoadConfig(r *Repo) (*Config, error) {
	cfg := &Config{
		repo: r,
	}

	err := cfg.getUserConfig()
	if err != nil {
		return nil, err
	}

	err = cfg.getRepoConfig()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// Writes the in-memory index back to disk
func (c *Config) CommitLocal() error {
	tmp := filepath.Join(LOCAL_LEFT_DIR, CONFIG_NAME) + ".tmp"
	f, err := c.repo.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	err = c.tomlEncode(f)
	if err != nil {
		return err
	}

	return c.repo.root.Rename(tmp, filepath.Join(LOCAL_LEFT_DIR, CONFIG_NAME))
}

func (c *Config) tomlEncode(f *os.File) error {
	if err := toml.NewEncoder(f).Encode(c); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func (c *Config) getUserConfig() error {
	configDir, ok := os.LookupEnv(USER_CONFIG_VAR)
	if ok {
		return c.applyConfig(filepath.Join(configDir, USER_LEFT_DIR, CONFIG_NAME))
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return c.applyConfig(filepath.Join(homeDir, USER_CONFIG_DIR, USER_LEFT_DIR, CONFIG_NAME))
}

func (c *Config) getRepoConfig() error {
	return c.applyConfig(filepath.Join(c.repo.RootPath, LOCAL_LEFT_DIR, CONFIG_NAME))
}

func (c *Config) applyConfig(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = toml.NewDecoder(file).Decode(c)
	if err != nil {
		return err
	}

	return nil
}
