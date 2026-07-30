package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

// Service is one row of the inventory.
type Service struct {
	Name    string `yaml:"name"`
	Owner   string `yaml:"owner"`
	Env     string `yaml:"env"`
	Port    int    `yaml:"port"`
	Healthy bool   `yaml:"healthy"`
}

// Inventory is the top level of the config file.
type Inventory struct {
	Cluster  string    `yaml:"cluster"`
	Services []Service `yaml:"services"`
}

func loadInventory(path string) (*Inventory, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var inv Inventory
	if err := yaml.Unmarshal(raw, &inv); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(inv.Services) == 0 {
		return nil, fmt.Errorf("%s: no services defined", path)
	}
	return &inv, nil
}
