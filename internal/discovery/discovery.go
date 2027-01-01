package discovery

import (
	"context"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/config"
	"github.com/linuxsuren/netweaver/internal/model"
	"net"
	"strings"
	"time"
)

type Scanner struct {
	Rules   []string
	Timeout time.Duration
}

func (s Scanner) Scan(ctx context.Context, target string) (model.Node, error) {
	if !config.Allowed(target, s.Rules) {
		return model.Node{}, fmt.Errorf("target %q is outside allowlist", target)
	}
	d := net.Dialer{Timeout: s.Timeout}
	conn, err := d.DialContext(ctx, "tcp", target)
	status := "unreachable"
	if err == nil {
		status = "reachable"
		_ = conn.Close()
	}
	protocol := "tcp"
	if _, p, e := net.SplitHostPort(target); e == nil {
		protocol = "tcp/" + strings.TrimSpace(p)
	}
	return model.Node{ID: target, Address: target, Protocol: protocol, Status: status, LastSeen: time.Now().UTC()}, err
}
