package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// localID is the sidebar item of the local shell, which no file stores.
const localID = "local"

// host is a saved connection: what the sidebar lists and the form edits.
// Secret is the password, encrypted with the account of the current user
// when the settings say to keep it, and empty otherwise.
type host struct {
	Name   string `json:"name,omitempty"`
	Host   string `json:"host"`
	Port   int    `json:"port,omitempty"`
	User   string `json:"user,omitempty"`
	Key    string `json:"key,omitempty"`
	Secret string `json:"secret,omitempty"`
	// Group is the panel group the host shows in, empty for ungrouped.
	Group string `json:"group,omitempty"`
}

// savedPassword is the password this host kept, empty when there is none
// or it cannot be read back, for example after the file moved to another
// account.
func (h host) savedPassword() string {
	if h.Secret == "" {
		return ""
	}
	password, err := unprotect(h.Secret)
	if err != nil {
		return ""
	}
	return password
}

func (h host) port() int {
	if h.Port == 0 {
		return 22
	}
	return h.Port
}

// id is what tells two hosts apart: the same address is one tab.
func (h host) id() string {
	return h.User + "@" + h.Host + ":" + strconv.Itoa(h.port())
}

// label is the name the sidebar and the tab show.
func (h host) label() string {
	if h.Name != "" {
		return h.Name
	}
	if h.User != "" {
		return h.User + "@" + h.Host
	}
	return h.Host
}

func (h host) config(password string, insecure bool) config {
	return config{
		Host:            h.Host,
		Port:            h.Port,
		User:            h.User,
		Key:             h.Key,
		Password:        password,
		InsecureHostKey: insecure,
	}
}

// hostsFile is the saved state: the hosts. The host key policy is not
// saved, since a file that turns checking off would keep it off long
// after the reason for it is gone; -insecure-hostkey says so per run.
type hostsFile struct {
	Hosts []host `json:"hosts"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "hosts.json"), nil
}

// loadHosts reads the saved hosts, empty when the file is not there yet.
func loadHosts() (hostsFile, error) {
	var f hostsFile
	path, err := configPath()
	if err != nil {
		return f, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

func saveHosts(f hostsFile) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
