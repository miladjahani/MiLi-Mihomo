//go:build !linux

package decoy

import (
	"context"
	"net"
)

func newDecoyConn(_ context.Context, conn net.Conn, _ *decoyOption, _ []Controller) (net.Conn, error) {
	return conn, nil
}

func MeasureHop(context.Context, net.Conn) int { return -1 }
