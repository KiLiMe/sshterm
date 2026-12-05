package app

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// errNoHome is why an import can read nothing: the file lives in a home
// folder this machine did not name.
var errNoHome = errors.New("there is no home folder to read it from")

// sshAliases lists the names ~/.ssh/config gives hosts, in the order the
// file has them, and why it named none when it could not be read: a file
// that is not there, one that will not open and one that does not parse are
// three different answers, and the window that reports an import says which
// (ADR-74). A pattern with a wildcard stands for many hosts and is not one of
// them, so it is left out.
func sshAliases() ([]string, error) {
	path := sshConfigPath()
	if path == "" {
		return nil, errNoHome
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, err := ssh_config.Decode(f)
	if err != nil {
		return nil, err
	}
	var names []string
	seen := map[string]bool{}
	for _, h := range cfg.Hosts {
		for _, p := range h.Patterns {
			name := p.String()
			if name == "" || strings.ContainsAny(name, "*?!") || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// sshImport is the hosts ~/.ssh/config names that the list already saved
// does not have: the alias is the name, the address, user and key are what
// ssh would use for it. A file that could not be read is an error, since
// "nothing new" and "nothing read" are different answers to give.
func sshImport(hs []host) ([]host, error) {
	aliases, err := sshAliases()
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, h := range hs {
		have[h.ID()] = true
	}
	var adds []host
	for _, alias := range aliases {
		cfg := sshConfig(config{Host: alias})
		h := host{Name: alias, Host: cfg.Host, Port: cfg.Port, User: cfg.User, Key: cfg.Key}
		if have[h.ID()] {
			continue
		}
		have[h.ID()] = true
		adds = append(adds, h)
	}
	return adds, nil
}

// sshFile is what ~/.ssh/config says. It is a variable so a test can
// answer for it, without a file in the way.
var sshFile sshSettings = sshConfigFile{}

// sshSettings is the part of the ssh_config package the app uses.
type sshSettings interface {
	Get(alias, key string) string
	GetAll(alias, key string) []string
	Default(key string) string
}

type sshConfigFile struct{}

func (sshConfigFile) Get(alias, key string) string      { return ssh_config.Get(alias, key) }
func (sshConfigFile) GetAll(alias, key string) []string { return ssh_config.GetAll(alias, key) }
func (sshConfigFile) Default(key string) string         { return ssh_config.Default(key) }

// sshConfig fills in what ~/.ssh/config says about the host, the way ssh
// reads it: the name in the form may be a Host alias, whose HostName is
// the real one, and the block may give the user, the port, the key, and
// a jump host. What the form or a flag already said wins.
func sshConfig(cfg config) config {
	alias := cfg.Host
	if alias == "" {
		return cfg
	}
	if name := sshFile.Get(alias, "HostName"); name != "" && name != alias && name != "%h" {
		cfg.Host = expandTokens(name, alias)
	}
	if cfg.User == "" {
		cfg.User = sshValue(alias, "User")
	}
	if cfg.Port == 0 {
		if p := sshValue(alias, "Port"); p != "" {
			if n, err := strconv.Atoi(p); err == nil {
				cfg.Port = n
			}
		}
	}
	if cfg.Key == "" {
		for _, file := range sshFile.GetAll(alias, "IdentityFile") {
			if file == sshFile.Default("IdentityFile") {
				continue // what the package says when the file names none
			}
			cfg.Key = expandTokens(file, cfg.Host)
			break
		}
	}
	if jump := sshValue(alias, "ProxyJump"); cfg.Jump == "" && !strings.EqualFold(jump, "none") {
		cfg.Jump = jump
	}
	return cfg
}

// sshValue reads a setting, or "" when the file does not set it and the
// answer would only be the package's default, as Port 22 and a key that
// OpenSSH stopped using in 2005.
func sshValue(alias, key string) string {
	value := sshFile.Get(alias, key)
	if value == sshFile.Default(key) {
		return ""
	}
	return value
}

// jumpHost reads the forms ssh accepts for ProxyJump, which are the ones
// parseAddress reads: host, user@host, and either with :port. A spec that is
// neither is taken as the host it says it is, since a jump host has no form
// to complain on.
func jumpHost(spec string) config {
	cfg := config{Host: strings.TrimSpace(spec)}
	if a, err := parseAddress(spec); err == nil {
		cfg.User, cfg.Host, cfg.Port = a.User, a.Host, a.Port
	}
	return cfg
}

// expandTokens replaces the parts of an ssh_config value that name the
// home directory and the host, which the file may write as ~, %d and %h.
func expandTokens(value, hostname string) string {
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(value, "~/") {
		value = filepath.Join(home, value[2:])
	}
	if !strings.Contains(value, "%") {
		return value
	}
	value = strings.ReplaceAll(value, "%%", "\x00")
	value = strings.ReplaceAll(value, "%d", home)
	value = strings.ReplaceAll(value, "%h", hostname)
	return strings.ReplaceAll(value, "\x00", "%")
}
