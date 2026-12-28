package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moond4rk/ccstatus/internal/config"
	"github.com/moond4rk/ccstatus/internal/status"
)

func TestRateLimitPercentIsClamped(t *testing.T) {
	settings := config.DefaultSettings()
	ctx := RenderContext{Data: &status.Session{RateLimits: &status.RateLimits{
		FiveHour: &status.RateLimitWindow{UsedPercentage: floatPtr(104.2)},
		SevenDay: &status.RateLimitWindow{UsedPercentage: floatPtr(-3)},
	}}}

	tests := []struct {
		widget string
		item   config.WidgetItem
		want   string
	}{
		{"rate-limit-5h", config.WidgetItem{}, "100%"},
		{"rate-limit-5h", config.WidgetItem{RawValue: true}, "100.0"},
		{"rate-limit-5h", config.WidgetItem{Display: "bar", BarWidth: 4}, "▓▓▓▓ 100%"},
		{"rate-limit-7d", config.WidgetItem{}, "0%"},
		{"rate-limits", config.WidgetItem{}, "5h: 100% / 7d: 0%"},
	}
	for _, tt := range tests {
		t.Run(tt.widget, func(t *testing.T) {
			assert.Equal(t, tt.want, Get(tt.widget).Render(&tt.item, ctx, &settings))
		})
	}
}

func TestRateLimitForecast(t *testing.T) {
	settings := config.DefaultSettings()
	now := time.Unix(1_798_457_727, 0)
	window := func(used float64, left time.Duration) *status.RateLimitWindow {
		return &status.RateLimitWindow{UsedPercentage: &used, ResetsAt: int64Ptr(now.Add(left).Unix())}
	}
	const hour, day = time.Hour, 24 * time.Hour

	tests := []struct {
		name      string
		widget    string
		window    *status.RateLimitWindow
		raw       bool
		want      string
		wantValue float64
	}{
		{"half of the window left", "rate-limit-5h", window(19, 150*time.Minute), false, "19% → 38%", 38},
		{"over the limit at this pace", "rate-limit-5h", window(60, 3*hour), false, "60% → 150%", 150},
		{"the window is over", "rate-limit-5h", window(40, 0), false, "40% → 40%", 40},
		{"raw", "rate-limit-5h", window(19, 150*time.Minute), true, "19.0 → 38.0", 38},
		{"a tenth of the window has run", "rate-limit-5h", window(4, 270*time.Minute), false, "4% → 40%", 40},
		{"too early to tell", "rate-limit-5h", window(4, 271*time.Minute), false, "4%", 4},
		{"the week is measured against seven days", "rate-limit-7d", window(19, 78*hour+24*time.Minute), false, "19% → 36%", 35.6},
		{"reset time already past", "rate-limit-5h", window(40, -time.Minute), false, "40%", 40},
		{"reset time further away than a window", "rate-limit-7d", window(40, 8*day), false, "40%", 40},
		{"no reset time", "rate-limit-5h", &status.RateLimitWindow{UsedPercentage: floatPtr(40)}, false, "40%", 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits := &status.RateLimits{FiveHour: tt.window}
			if tt.widget == "rate-limit-7d" {
				limits = &status.RateLimits{SevenDay: tt.window}
			}
			ctx := RenderContext{Now: now, Data: &status.Session{RateLimits: limits}}
			item := config.WidgetItem{Display: "forecast", RawValue: tt.raw}
			w := Get(tt.widget)
			assert.Equal(t, tt.want, w.Render(&item, ctx, &settings))

			value, ok := w.(Valuer).Value(&item, ctx)
			require.True(t, ok)
			assert.InDelta(t, tt.wantValue, value, 0.1, "thresholds follow the forecast")
			value, ok = w.(Valuer).Value(&config.WidgetItem{}, ctx)
			require.True(t, ok)
			assert.InDelta(t, *tt.window.UsedPercentage, value, 0, "without the display they follow the usage")
		})
	}

	t.Run("no usage, nothing to show", func(t *testing.T) {
		ctx := RenderContext{Now: now, Data: &status.Session{RateLimits: &status.RateLimits{
			FiveHour: &status.RateLimitWindow{ResetsAt: int64Ptr(now.Add(hour).Unix())},
		}}}
		item := displayItem("forecast")
		assert.Empty(t, Get("rate-limit-5h").Render(&item, ctx, &settings))
		_, ok := Get("rate-limit-5h").(Valuer).Value(&item, ctx)
		assert.False(t, ok)
	})

	t.Run("the combined widget forecasts each window but the spend limit", func(t *testing.T) {
		ctx := RenderContext{Now: now, Data: &status.Session{RateLimits: &status.RateLimits{
			FiveHour:   window(3, 270*time.Minute),
			SevenDay:   window(41, 126*hour),
			SpendLimit: &status.SpendLimit{RateLimitWindow: *window(63, 12*day)},
		}}}
		item := displayItem("forecast")
		w := Get("rate-limits")
		assert.Equal(t, "5h: 3% → 30% / 7d: 41% → 164% / spend: 63%", w.Render(&item, ctx, &settings))
		value, ok := w.(Valuer).Value(&item, ctx)
		require.True(t, ok)
		assert.InDelta(t, 164, value, 0.1, "the highest forecast drives the color")
		value, ok = w.(Valuer).Value(&config.WidgetItem{}, ctx)
		require.True(t, ok)
		assert.InDelta(t, 63, value, 0)
	})
}

func TestDisplayModes(t *testing.T) {
	tests := []struct {
		widget string
		want   []string
		wantOK bool
	}{
		{"rate-limit-5h", []string{"percent", "bar", "reset", "full", "forecast"}, true},
		{"rate-limit-7d", []string{"percent", "bar", "reset", "full", "forecast"}, true},
		{"rate-limits", []string{"percent", "forecast"}, true},
		{"context-length", []string{"tokens", "window"}, true},
		{"block-timer", []string{"time", "bar", "percent"}, true},
		{"added-dirs", []string{"count", "list"}, true},
		{"model", nil, false},
		{"no-such-widget", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.widget, func(t *testing.T) {
			modes, ok := DisplayModes(tt.widget)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, modes)
		})
	}
}
