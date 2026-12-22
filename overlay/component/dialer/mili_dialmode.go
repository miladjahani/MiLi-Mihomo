package dialer

import (
	"context"
	"net"
	"strings"

	"github.com/metacubex/mihomo/component/dialer/decoy"
	"github.com/metacubex/mihomo/log"
)

// WithDialMode enables MiLi-Core zero-copy kernel SNI-Spoofing (mili.* / Decoy222.*)
// on dialed TCP connections across all Mihomo & Android Concord outbounds.
func WithDialMode(mode string) Option {
	return func(opt *option) {
		opt.dialMode = strings.TrimSpace(mode)
	}
}

func cutMiLiPrefix(entry string) (string, bool) {
	trimmed := strings.TrimSpace(entry)
	low := strings.ToLower(trimmed)
	if strings.HasPrefix(low, "mili.") {
		return trimmed[5:], true
	}
	if strings.HasPrefix(low, "milistealth.") {
		return trimmed[12:], true
	}
	if strings.HasPrefix(low, "decoy222.") {
		return trimmed[9:], true
	}
	return "", false
}

func wrapMiLiDialMode(ctx context.Context, conn net.Conn, opt option) (net.Conn, error) {
	if opt.dialMode == "" {
		return conn, nil
	}
	spec, ok := cutMiLiPrefix(opt.dialMode)
	if !ok {
		return conn, nil
	}
	dOpt, valid := decoy.Parse(spec)
	if !valid || dOpt == nil || dOpt.Embedded() {
		log.Warnln("[MiLi] ignoring unsupported dial-mode %q", opt.dialMode)
		return conn, nil
	}
	var controllers []decoy.Controller
	if DefaultSocketHook != nil {
		controllers = append(controllers, DefaultSocketHook)
	}
	wrapped, err := decoy.NewConn(ctx, conn, dOpt, controllers)
	if err != nil {
		log.Warnln("[MiLi] decoy wrap failed (%v); falling back to raw conn", err)
		return conn, nil
	}
	return wrapped, nil
}
