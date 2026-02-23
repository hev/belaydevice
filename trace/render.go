package trace

import (
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	colorReset   = "\033[0m"
	colorGray    = "\033[90m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorRed     = "\033[1;31m"
	colorDim     = "\033[2m"
	colorBold    = "\033[1m"
	colorCyan    = "\033[36m"

	warnThreshold = 60.0 // context utilization warning threshold (%)
	thermoWidth   = 10   // character width of thermobar
)

// sparkChars maps 0-7 to block elements for sparkline rendering.
var sparkChars = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// RenderTree writes the full trace tree to w with colored output.
func RenderTree(w io.Writer, root *Node) {
	renderNode(w, root, "", true, true)
}

func renderNode(w io.Writer, n *Node, prefix string, isLast bool, isRoot bool) {
	var connector string
	if isRoot {
		connector = "> "
	} else if isLast {
		connector = "└── "
	} else {
		connector = "├── "
	}

	line := prefix + connector + formatNodeLine(n)
	fmt.Fprintln(w, line)

	// Build child prefix
	var childPrefix string
	if isRoot {
		childPrefix = "  "
	} else if isLast {
		childPrefix = prefix + "    "
	} else {
		childPrefix = prefix + "│   "
	}

	for i, child := range n.Children {
		last := i == len(n.Children)-1
		renderNode(w, child, childPrefix, last, false)
	}
}

func formatNodeLine(n *Node) string {
	// Marker nodes: dimmed ID + cyan diamond + agent name
	if n.NodeType == "marker" {
		label := n.AgentName
		if label == "" {
			label = "marker"
		}
		return fmt.Sprintf("%s%s%s  %s◆%s  %s%s%s",
			colorDim, n.ID, colorReset,
			colorCyan, colorReset,
			colorDim, label, colorReset)
	}

	var parts []string

	// ID
	parts = append(parts, fmt.Sprintf("%s%s%s", colorBold, n.ID, colorReset))

	// Trace label or agent name
	isTrace := n.NodeType == "trace"
	if isTrace {
		label := "trace"
		if n.AgentName != "" {
			label = n.AgentName
		}
		parts = append(parts, fmt.Sprintf("%s%s%s", colorDim, label, colorReset))
	} else if n.AgentName != "" {
		parts = append(parts, fmt.Sprintf("%s%s%s", colorGreen, n.AgentName, colorReset))
	}

	// Model (short name)
	if n.Model != "" {
		parts = append(parts, shortModel(n.Model))
	}

	// Duration
	if n.DurationMS > 0 {
		parts = append(parts, formatDuration(n.DurationMS))
	}

	// Cost
	if isTrace {
		parts = append(parts, formatCost(n.TotalCost()))
	} else if n.CostUSD > 0 {
		parts = append(parts, formatCost(n.CostUSD))
	} else if len(n.Children) > 0 {
		parts = append(parts, formatCost(n.TotalCost()))
	}

	// Context utilization: sparkline for parents, thermobar for leaves
	if len(n.TurnChildren()) > 0 && !isTrace {
		// Parent phase: sparkline + avg% (using TurnChildren to skip markers)
		pcts := n.ChildContextPcts()
		avg := n.AvgChildContextPct()
		parts = append(parts, formatSparkline(pcts)+" "+formatPctColored(avg))
	} else if n.ContextWindow > 0 && !isTrace {
		// Leaf turn: thermobar
		pct := n.ContextPct()
		parts = append(parts, formatThermobar(pct)+"  "+formatPctColored(pct))
	}

	// Tokens
	if isTrace {
		in := n.TotalInputTokens()
		out := n.TotalOutputTokens()
		parts = append(parts, fmt.Sprintf("%s%s↑ %s↓%s", colorGray, formatTokenCount(in), formatTokenCount(out), colorReset))
		// Warning count
		warnings, total := n.WarningCount(warnThreshold)
		if warnings > 0 {
			parts = append(parts, fmt.Sprintf("%s%d/%d ⚠%s", colorYellow, warnings, total, colorReset))
		}
	} else {
		if n.InputTokens > 0 || n.OutputTokens > 0 {
			parts = append(parts, fmt.Sprintf("%s%s↑ %s↓%s", colorGray, formatTokenCount(n.InputTokens), formatTokenCount(n.OutputTokens), colorReset))
		}
		// Warning indicator for leaves and parent phases
		if len(n.TurnChildren()) > 0 {
			if n.AvgChildContextPct() > warnThreshold {
				parts = append(parts, fmt.Sprintf("%s⚠%s", colorYellow, colorReset))
			}
		} else if n.ContextPct() > warnThreshold {
			parts = append(parts, fmt.Sprintf("%s⚠%s", colorYellow, colorReset))
		}
	}

	return strings.Join(parts, "  ")
}

// formatThermobar renders a 10-char bar: ██████░░░░ with color based on pct.
func formatThermobar(pct float64) string {
	filled := int(pct / 100 * float64(thermoWidth))
	if filled > thermoWidth {
		filled = thermoWidth
	}
	if filled < 0 {
		filled = 0
	}
	color := pctColor(pct)
	return fmt.Sprintf("%s%s%s%s%s",
		color,
		strings.Repeat("█", filled),
		colorDim,
		strings.Repeat("░", thermoWidth-filled),
		colorReset,
	)
}

// formatSparkline renders a sparkline from a slice of percentages.
// Each value maps to one of 8 block chars (▁▂▃▄▅▆▇█).
// Characters are individually colored based on their value.
func formatSparkline(pcts []float64) string {
	var b strings.Builder
	for _, pct := range pcts {
		idx := int(pct / 100 * 7)
		if idx > 7 {
			idx = 7
		}
		if idx < 0 {
			idx = 0
		}
		color := pctColor(pct)
		b.WriteString(color)
		b.WriteRune(sparkChars[idx])
	}
	b.WriteString(colorReset)
	return b.String()
}

// formatPctColored returns "avg:XX%" or "XX%" colored by threshold.
func formatPctColored(pct float64) string {
	color := pctColor(pct)
	return fmt.Sprintf("%s%.0f%%%s", color, pct, colorReset)
}

// pctColor returns the ANSI color for a context utilization percentage.
// Green < 60%, Yellow 60-80%, Red > 80%.
func pctColor(pct float64) string {
	switch {
	case pct > 80:
		return colorRed
	case pct > warnThreshold:
		return colorYellow
	default:
		return colorGreen
	}
}

func formatCost(cost float64) string {
	return fmt.Sprintf("%s$%.4f%s", colorGreen, cost, colorReset)
}

func formatTokenCount(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

func formatDuration(ms int64) string {
	d := time.Duration(ms) * time.Millisecond
	if d < time.Second {
		return fmt.Sprintf("%dms", ms)
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}

// shortModel returns a compact model name for display.
func shortModel(model string) string {
	switch model {
	case "claude-opus-4-6":
		return "opus"
	case "claude-sonnet-4-5-20250929":
		return "sonnet"
	case "claude-haiku-4-5-20251001":
		return "haiku"
	default:
		return model
	}
}
