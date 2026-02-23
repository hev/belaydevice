package trace

// Node represents a single node in an agent trace tree.
// The hierarchy is: trace > phase/marker > tool_call.
// Marker nodes represent phase-transition events and carry zero tokens/cost.
type Node struct {
	ID            string  `json:"id"`                        // Short ID (first 8 chars of full UUID)
	NodeType      string  `json:"node_type"`                 // "trace", "phase", "tool_call", or "marker"
	AgentName     string  `json:"agent_name"`                // e.g. "subreddit-discovery" (phases), "search_reddit" (tool_calls)
	Model         string  `json:"model,omitempty"`           // e.g. "claude-haiku-4-5-20251001"
	DurationMS    int64   `json:"duration_ms"`               // Wall-clock duration in milliseconds
	CostUSD       float64 `json:"cost_usd"`                  // Total cost in USD
	InputTokens   int     `json:"input_tokens"`              // Tokens sent to the model
	OutputTokens  int     `json:"output_tokens"`             // Tokens received from the model
	ContextWindow int     `json:"context_window,omitempty"`  // Max context window for this model
	Children      []*Node `json:"children,omitempty"`        // Child nodes (tool_calls under a phase, phases/markers under a trace)
}

// TurnChildren returns only the non-marker children of this node.
func (n *Node) TurnChildren() []*Node {
	var turns []*Node
	for _, c := range n.Children {
		if c.NodeType != "marker" {
			turns = append(turns, c)
		}
	}
	return turns
}

// ContextPct returns the context utilization as a percentage (0-100).
// Computed as input tokens / context window.
func (n *Node) ContextPct() float64 {
	if n.ContextWindow <= 0 {
		return 0
	}
	pct := float64(n.InputTokens) / float64(n.ContextWindow) * 100
	if pct > 100 {
		return 100
	}
	return pct
}

// AvgChildContextPct returns the average context utilization across all
// direct non-marker children. Returns 0 if there are no such children.
func (n *Node) AvgChildContextPct() float64 {
	turns := n.TurnChildren()
	if len(turns) == 0 {
		return 0
	}
	var sum float64
	for _, c := range turns {
		if len(c.TurnChildren()) > 0 {
			sum += c.AvgChildContextPct()
		} else {
			sum += c.ContextPct()
		}
	}
	return sum / float64(len(turns))
}

// ChildContextPcts returns the context utilization percentage for each
// direct non-marker child, in order. Used for rendering sparklines on parent nodes.
func (n *Node) ChildContextPcts() []float64 {
	turns := n.TurnChildren()
	pcts := make([]float64, len(turns))
	for i, c := range turns {
		if len(c.TurnChildren()) > 0 {
			pcts[i] = c.AvgChildContextPct()
		} else {
			pcts[i] = c.ContextPct()
		}
	}
	return pcts
}

// TotalCost returns the sum of CostUSD across all descendants.
// If the node has no children, returns its own CostUSD.
func (n *Node) TotalCost() float64 {
	if len(n.Children) == 0 {
		return n.CostUSD
	}
	var total float64
	for _, c := range n.Children {
		total += c.TotalCost()
	}
	return total
}

// TotalInputTokens returns the total input tokens for this node.
// For nodes with children, it sums children that have their own InputTokens set
// (phases store final totals). For leaf nodes, returns the node's own value.
func (n *Node) TotalInputTokens() int {
	if len(n.Children) == 0 {
		return n.InputTokens
	}
	// If this node has its own token count, use it (phases store final totals).
	if n.InputTokens > 0 {
		return n.InputTokens
	}
	var total int
	for _, c := range n.Children {
		total += c.TotalInputTokens()
	}
	return total
}

// TotalOutputTokens returns the total output tokens for this node.
// For nodes with children, it sums children that have their own OutputTokens set
// (phases store final totals). For leaf nodes, returns the node's own value.
func (n *Node) TotalOutputTokens() int {
	if len(n.Children) == 0 {
		return n.OutputTokens
	}
	// If this node has its own token count, use it (phases store final totals).
	if n.OutputTokens > 0 {
		return n.OutputTokens
	}
	var total int
	for _, c := range n.Children {
		total += c.TotalOutputTokens()
	}
	return total
}

// WarningCount returns the number of non-marker leaf descendants exceeding the
// given context utilization threshold (0-100).
func (n *Node) WarningCount(threshold float64) (warnings, total int) {
	if n.NodeType == "marker" {
		return 0, 0
	}
	if len(n.Children) == 0 {
		if n.ContextPct() > threshold {
			return 1, 1
		}
		return 0, 1
	}
	for _, c := range n.Children {
		w, t := c.WarningCount(threshold)
		warnings += w
		total += t
	}
	return warnings, total
}
