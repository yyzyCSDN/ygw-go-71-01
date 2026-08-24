package main

import "errors"

type Config struct {
	Addr    string
	DataDir string
}

func (c Config) Validate() error {
	if c.Addr == "" {
		return errors.New("listen address is required")
	}
	if c.DataDir == "" {
		return errors.New("data directory is required")
	}
	return nil
}
