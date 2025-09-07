package log

import (
	"context"
	"log/slog"
	"os"
	"strconv"
)

func init() {
	var handler slog.Handler

	isProduction, _ := strconv.ParseBool(os.Getenv("IS_PRODUCTION"))
	if isProduction {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelDebug,
		})
	}

	logger := slog.New(&logHandler{handler})
	slog.SetDefault(logger)
}

type logHandler struct {
	slog.Handler
}

func (h *logHandler) Handle(ctx context.Context, r slog.Record) error {
	logID, ok := GetLogID(ctx)
	if ok {
		r.AddAttrs(slog.String("trace_id", logID))
	}

	return h.Handler.Handle(ctx, r)
}
