package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Listen           string
	AllowedTargets   []string
	ProbeTimeoutMs   int
	DataFile         string
	EnrollmentSecret string
	OperatorToken    string
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	c := Config{Listen: "127.0.0.1:8080", ProbeTimeoutMs: 800, DataFile: "data/netweaver.json", EnrollmentSecret: "change-me-in-production", OperatorToken: "change-me-operator"}
	section := ""
	for _, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			continue
		}
		if strings.HasPrefix(line, "-") {
			if section == "allowed_targets" {
				c.AllowedTargets = append(c.AllowedTargets, strings.TrimSpace(strings.TrimPrefix(line, "-")))
			}
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		k, v := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		v = strings.Trim(v, "\"")
		switch k {
		case "listen":
			c.Listen = v
		case "data_file":
			c.DataFile = v
		case "enrollment_secret":
			c.EnrollmentSecret = v
		case "operator_token":
			c.OperatorToken = v
		case "probe_timeout_ms":
			n, e := strconv.Atoi(v)
			if e != nil {
				return c, fmt.Errorf("probe_timeout_ms: %w", e)
			}
			c.ProbeTimeoutMs = n
		}
	}
	if len(c.AllowedTargets) == 0 {
		return c, fmt.Errorf("allowed_targets must contain at least one CIDR or host")
	}
	return c, nil
}
func Allowed(target string, rules []string) bool {
	host, _, err := net.SplitHostPort(target)
	if err != nil {
		host = target
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, r := range rules {
		if _, n, e := net.ParseCIDR(r); e == nil && n.Contains(ip) {
			return true
		}
		if r == host {
			return true
		}
	}
	return false
}
