package main

import "testing"

func TestConfigValidate(t *testing.T) {
	if err := (Config{Addr: "127.0.0.1:8090", DataDir: "./data"}).Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if err := (Config{Addr: "", DataDir: "./data"}).Validate(); err == nil {
		t.Fatal("empty addr accepted")
	}
	if err := (Config{Addr: "127.0.0.1:8090", DataDir: ""}).Validate(); err == nil {
		t.Fatal("empty data dir accepted")
	}
}
