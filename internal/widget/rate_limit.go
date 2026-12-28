package widget

import (
	"fmt"
	"strings"
	"time"

	"github.com/moond4rk/ccstatus/internal/config"
	"github.com/moond4rk/ccstatus/internal/status"
)

const (
	fiveHourLength = 5 * time.Hour
	sevenDayLength = 7 * 24 * time.Hour

	// A forecast waits for a tenth of the window: until then a few requests would swing it.
	forecastAfter = 10

	forecastDisplay = "forecast"
)

// rateLimitExtractor returns the rate-limit window a widget displays, or nil.
type rateLimitExtractor func(data *status.Session) *status.RateLimitWindow

// RateLimitWidget displays a Claude.ai subscription rate-limit window.
// Display modes:
//   - "percent" (default): "45%" from used_percentage
//   - "bar": a block progress bar, e.g. "▓▓▓▓░░░░░░ 45%" (width via barWidth)
//   - "reset": time until the window resets, e.g. "2h13m"
//   - "full": "45% / 2h13m"
//   - "forecast": the usage now and, at this pace, when the window resets,
//     "19% → 36%"; just "19%" while it is too early to tell
//
// Renders empty when the relevant data is absent (accounts with no subscription
// limits, or before the first API response).
type RateLimitWidget struct {
	extract       rateLimitExtractor
	length        time.Duration
	description   string
	defaultPrefix string
}

// Render returns the rate-limit display for the configured window and mode.
func (w *RateLimitWidget) Render(item *config.WidgetItem, ctx RenderContext, _ *config.Settings) string {
	if ctx.Data == nil {
		return ""
	}
	window := w.extract(ctx.Data)
	if window == nil {
		return ""
	}

	switch displayMode(item, "percent") {
	case BarDisplay:
		return rateLimitBar(window, barWidthFor(item))
	case "reset":
		return rateLimitTimeToReset(window, ctx.now())
	case "full":
		pct := rateLimitPercent(window, item.RawValue)
		rst := rateLimitTimeToReset(window, ctx.now())
		switch {
		case pct == "":
			return rst
		case rst == "":
			return pct
		default:
			return pct + " / " + rst
		}
	case forecastDisplay:
		return rateLimitForecast(window, w.length, ctx.now(), item.RawValue)
	default:
		return rateLimitPercent(window, item.RawValue)
	}
}

func rateLimitPercent(window *status.RateLimitWindow, raw bool) string {
	if window.UsedPercentage == nil {
		return ""
	}
	return formatRateLimit(clampPercent(*window.UsedPercentage), raw)
}

func formatRateLimit(pct float64, raw bool) string {
	if raw {
		return fmt.Sprintf("%.1f", pct)
	}
	return fmt.Sprintf("%.0f%%", pct)
}

func rateLimitForecast(window *status.RateLimitWindow, length time.Duration, now time.Time, raw bool) string {
	used := rateLimitPercent(window, raw)
	pct, ok := forecast(window, length, now)
	if !ok {
		return used
	}
	return used + " → " + formatRateLimit(pct, raw)
}

// forecast extends the usage so far in a straight line to the end of a window of
// the given length: 19% with half of it left makes 38%. It reports false when
// data is missing, too early in the window, and for a reset time outside it.
func forecast(window *status.RateLimitWindow, length time.Duration, now time.Time) (float64, bool) {
	if window.UsedPercentage == nil || window.ResetsAt == nil {
		return 0, false
	}
	run := length - time.Unix(*window.ResetsAt, 0).Sub(now)
	if run < length/forecastAfter || run > length {
		return 0, false
	}
	return clampPercent(*window.UsedPercentage) * float64(length) / float64(run), true
}

// rateLimitValue returns the number that selects a window's threshold colors:
// the forecast when display shows one, the usage otherwise.
func rateLimitValue(window *status.RateLimitWindow, length time.Duration, now time.Time, display string) (float64, bool) {
	if window == nil || window.UsedPercentage == nil {
		return 0, false
	}
	if display == forecastDisplay {
		if pct, ok := forecast(window, length, now); ok {
			return pct, true
		}
	}
	return clampPercent(*window.UsedPercentage), true
}

func rateLimitBar(window *status.RateLimitWindow, width int) string {
	if window.UsedPercentage == nil {
		return ""
	}
	pct := clampPercent(*window.UsedPercentage)
	return formatBlockBar(pct, width) + fmt.Sprintf(" %.0f%%", pct)
}

func rateLimitTimeToReset(window *status.RateLimitWindow, now time.Time) string {
	if window.ResetsAt == nil {
		return ""
	}
	remaining := max(time.Unix(*window.ResetsAt, 0).Sub(now), 0)
	return formatDuration(float64(remaining.Milliseconds()))
}

func fiveHourWindow(data *status.Session) *status.RateLimitWindow {
	if data.RateLimits == nil {
		return nil
	}
	return data.RateLimits.FiveHour
}

func sevenDayWindow(data *status.Session) *status.RateLimitWindow {
	if data.RateLimits == nil {
		return nil
	}
	return data.RateLimits.SevenDay
}

func (w *RateLimitWidget) displayModes() []string {
	return []string{"percent", BarDisplay, "reset", "full", forecastDisplay}
}

// DefaultColor returns the default foreground color.
func (w *RateLimitWidget) DefaultColor() string { return "yellow" }

// Description returns what this widget shows.
func (w *RateLimitWidget) Description() string { return w.description }

// SupportsRawValue returns true since the percent value can be shown without "%".
func (w *RateLimitWidget) SupportsRawValue() bool { return true }

// DefaultPrefix returns the default prefix for this widget.
func (w *RateLimitWidget) DefaultPrefix() string { return w.defaultPrefix }

// RateLimitsWidget displays the Claude.ai rate-limit windows and the gateway
// spend limit compactly, e.g. "5h: 3% / 7d: 12%" or "spend: $314.12/$500.00".
// Each limit is shown only when it has data; the widget renders empty (and so is
// omitted, prefix included) when none does — before the first API response, or
// for accounts with no limits. With display "forecast" the 5h and 7d windows
// read as they do in RateLimitWidget: "5h: 3% → 12% / 7d: 19% → 36%".
type RateLimitsWidget struct{}

// Render returns "5h: x% / 7d: y% / spend: $u/$l" for whichever limits have data.
func (w *RateLimitsWidget) Render(item *config.WidgetItem, ctx RenderContext, _ *config.Settings) string {
	if ctx.Data == nil || ctx.Data.RateLimits == nil {
		return ""
	}
	rl := ctx.Data.RateLimits
	usage := func(window *status.RateLimitWindow, length time.Duration) string {
		if item.Display == forecastDisplay {
			return rateLimitForecast(window, length, ctx.now(), false)
		}
		return rateLimitPercent(window, false)
	}
	var parts []string
	if win := rl.FiveHour; win != nil && win.UsedPercentage != nil {
		parts = append(parts, "5h: "+usage(win, fiveHourLength))
	}
	if win := rl.SevenDay; win != nil && win.UsedPercentage != nil {
		parts = append(parts, "7d: "+usage(win, sevenDayLength))
	}
	if rl.SpendLimit != nil {
		if spend := spendAmount(rl.SpendLimit, "/"); spend != "" {
			parts = append(parts, "spend: "+spend)
		}
	}
	return strings.Join(parts, " / ")
}

// Value returns the highest number across the limits shown, for threshold
// colors: a forecast where one is displayed, else the usage.
func (w *RateLimitsWidget) Value(item *config.WidgetItem, ctx RenderContext) (float64, bool) {
	if ctx.Data == nil || ctx.Data.RateLimits == nil {
		return 0, false
	}
	rl := ctx.Data.RateLimits
	best, found := 0.0, false
	consider := func(pct float64, ok bool) {
		if ok && (!found || pct > best) {
			best, found = pct, true
		}
	}
	consider(rateLimitValue(rl.FiveHour, fiveHourLength, ctx.now(), item.Display))
	consider(rateLimitValue(rl.SevenDay, sevenDayLength, ctx.now(), item.Display))
	if rl.SpendLimit != nil && rl.SpendLimit.UsedPercentage != nil {
		consider(*rl.SpendLimit.UsedPercentage, true)
	}
	return best, found
}

func (w *RateLimitsWidget) displayModes() []string { return []string{"percent", forecastDisplay} }

// Value returns the window's used percentage, clamped to 0-100, or its forecast
// in that mode, for threshold colors.
func (w *RateLimitWidget) Value(item *config.WidgetItem, ctx RenderContext) (float64, bool) {
	if ctx.Data == nil {
		return 0, false
	}
	return rateLimitValue(w.extract(ctx.Data), w.length, ctx.now(), item.Display)
}

// DefaultColor returns the default foreground color.
func (w *RateLimitsWidget) DefaultColor() string { return "yellow" }

// Description returns what this widget shows.
func (w *RateLimitsWidget) Description() string {
	return "Combined 5h/7d rate-limit usage and gateway spend limit"
}

// DefaultPrefix returns the default prefix for this widget.
func (w *RateLimitsWidget) DefaultPrefix() string { return "Limit " }
