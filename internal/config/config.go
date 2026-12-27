package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Name        string `json:"name"`
	Subtitle    string `json:"subtitle"`
	PromptName  string `json:"prompt_name"`
	MainColor   string `json:"main_color"`
	DeepColor   string `json:"deep_color"`
	EyeColor    string `json:"eye_color"`
	ShadeColor  string `json:"shade_color"`
	LightColor  string `json:"light_color"`
	Avatar      string `json:"avatar"`
	Animation   string `json:"animation"`
	ProjectsDir string `json:"projects_dir"`
}

// colors left empty are worked out from the main color
func Default() Config {
	return Config{
		Name:        "dev",
		Subtitle:    "den",
		PromptName:  "devden",
		MainColor:   "#7dd3fc",
		Avatar:      "cat",
		Animation:   "wag",
		ProjectsDir: "~/projects",
	}
}

func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "devden", "config.json"), nil
}

func Load() (Config, error) {
	cfg := Default()

	path, err := Path()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, err
	}
	if err == nil {
		// decoding over the defaults keeps any setting the file leaves out
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Default(), fmt.Errorf("invalid config %s: %w", path, err)
		}
	}

	cfg.fillColors()
	cfg.ProjectsDir, err = expandHome(cfg.ProjectsDir)
	return cfg, err
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path, err
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~")), nil
}
