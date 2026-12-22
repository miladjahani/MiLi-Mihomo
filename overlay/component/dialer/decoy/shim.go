package decoy

import (
	"context"
	"fmt"

	"github.com/metacubex/mihomo/log"
)

func newErr(args ...any) error {
	return fmt.Errorf("%s", fmt.Sprint(args...))
}

func logDebug(_ context.Context, args ...any) {
	log.Debugln("%s", fmt.Sprint(args...))
}

func logInfo(_ context.Context, args ...any) {
	log.Infoln("%s", fmt.Sprint(args...))
}

func logWarning(_ context.Context, args ...any) {
	log.Warnln("%s", fmt.Sprint(args...))
}
