package widget

import (
	"github.com/moond4rk/ccstatus/internal/config"
	"github.com/moond4rk/ccstatus/internal/status"
)

// ContextLengthWidget displays the tokens in the context window.
// Display modes:
//   - "tokens" (default): "46.4k"
//   - "window": the tokens and the size of the model's context window, "46.4k/1M"
type ContextLengthWidget struct{}

// Render returns the context length for the configured mode, or empty before the
// first API response.
func (w *ContextLengthWidget) Render(item *config.WidgetItem, ctx RenderContext, _ *config.Settings) string {
	length := contextLength(ctx)
	if length == 0 {
		return ""
	}
	out := status.FormatTokens(length)
	if displayMode(item, "tokens") == "window" {
		if size := ctx.Data.ContextWindow.ContextWindowSize; size != nil && *size > 0 {
			out += "/" + compactTokens(*size)
		}
	}
	return out
}

// Value returns the context length in tokens, for threshold colors.
func (w *ContextLengthWidget) Value(_ *config.WidgetItem, ctx RenderContext) (float64, bool) {
	length := contextLength(ctx)
	return float64(length), length > 0
}

func contextLength(ctx RenderContext) int {
	if ctx.Data == nil || ctx.Data.ContextWindow == nil || ctx.Data.ContextWindow.TotalInputTokens == nil {
		return 0
	}
	return *ctx.Data.ContextWindow.TotalInputTokens
}

func (w *ContextLengthWidget) displayModes() []string { return []string{"tokens", "window"} }

// DefaultColor returns the default foreground color.
func (w *ContextLengthWidget) DefaultColor() string { return defaultDimColor }

// Description returns what this widget shows.
func (w *ContextLengthWidget) Description() string {
	return "Tokens in the context window (input, cache reads and writes)"
}

// DefaultPrefix returns the default prefix.
func (w *ContextLengthWidget) DefaultPrefix() string { return "CtxLen: " }
