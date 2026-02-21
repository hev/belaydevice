package trace

// SampleTree returns a realistic agent trace tree for development and testing.
// Modeled after a hiveminer 5-phase pipeline: subreddit-discovery, thread-discovery,
// evaluate, extract, ranking. Marker nodes at the trace level represent phase-transition
// events. Each phase contains tool_call leaf nodes with growing context utilization.
func SampleTree() *Node {
	opusCtx := 200_000  // opus context window
	haikuCtx := 200_000 // haiku context window

	return &Node{
		ID: "9db91f1c", NodeType: "trace", DurationMS: 900_000,
		Children: []*Node{
			// Phase 0 marker
			{ID: "a1e0mark", NodeType: "marker", AgentName: "phase-0"},

			// Phase 0: subreddit-discovery (opus, ~3.5m, context 8K→95K)
			{
				ID: "4982980d", NodeType: "phase", AgentName: "subreddit-discovery",
				Model: "claude-opus-4-6", DurationMS: 210_000, CostUSD: 0.2180,
				InputTokens: 8000, OutputTokens: 4200, ContextWindow: opusCtx,
				Children: []*Node{
					{ID: "f12cf671", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 32_000, CostUSD: 0.0280, InputTokens: 8000, OutputTokens: 1800, ContextWindow: opusCtx},
					{ID: "d53bea7f", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 38_000, CostUSD: 0.0340, InputTokens: 18000, OutputTokens: 2100, ContextWindow: opusCtx},
					{ID: "67929df2", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 35_000, CostUSD: 0.0390, InputTokens: 35000, OutputTokens: 2400, ContextWindow: opusCtx},
					{ID: "672cf8db", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 40_000, CostUSD: 0.0420, InputTokens: 52000, OutputTokens: 2800, ContextWindow: opusCtx},
					{ID: "9fbf7be1", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 36_000, CostUSD: 0.0450, InputTokens: 74000, OutputTokens: 3100, ContextWindow: opusCtx},
					{ID: "0c002f39", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 29_000, CostUSD: 0.0300, InputTokens: 95000, OutputTokens: 2600, ContextWindow: opusCtx},
				},
			},

			// Phase 1 marker
			{ID: "b2f1mark", NodeType: "marker", AgentName: "phase-1"},

			// Phase 1: thread-discovery (opus, ~4m, context 12K→140K)
			{
				ID: "f2d498c1", NodeType: "phase", AgentName: "thread-discovery",
				Model: "claude-opus-4-6", DurationMS: 240_000, CostUSD: 0.2640,
				InputTokens: 12000, OutputTokens: 5800, ContextWindow: opusCtx,
				Children: []*Node{
					{ID: "3fd8e465", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 36_000, CostUSD: 0.0320, InputTokens: 12000, OutputTokens: 1600, ContextWindow: opusCtx},
					{ID: "599dd6db", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 42_000, CostUSD: 0.0410, InputTokens: 28000, OutputTokens: 2200, ContextWindow: opusCtx},
					{ID: "9a01c37a", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 44_000, CostUSD: 0.0480, InputTokens: 55000, OutputTokens: 3000, ContextWindow: opusCtx},
					{ID: "2c0cf843", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 38_000, CostUSD: 0.0510, InputTokens: 82000, OutputTokens: 3400, ContextWindow: opusCtx},
					{ID: "c9c669ab", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 40_000, CostUSD: 0.0530, InputTokens: 110000, OutputTokens: 3600, ContextWindow: opusCtx},
					{ID: "bf1a42ca", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 40_000, CostUSD: 0.0390, InputTokens: 140000, OutputTokens: 2800, ContextWindow: opusCtx},
				},
			},

			// Phase 2 marker
			{ID: "c3g2mark", NodeType: "marker", AgentName: "phase-2"},

			// Phase 2: evaluate (opus, ~3m, context 20K→145K)
			{
				ID: "476367b8", NodeType: "phase", AgentName: "evaluate",
				Model: "claude-opus-4-6", DurationMS: 180_000, CostUSD: 0.2310,
				InputTokens: 20000, OutputTokens: 6400, ContextWindow: opusCtx,
				Children: []*Node{
					{ID: "ae11d03d", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 28_000, CostUSD: 0.0350, InputTokens: 20000, OutputTokens: 2000, ContextWindow: opusCtx},
					{ID: "3bb032f3", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 32_000, CostUSD: 0.0400, InputTokens: 42000, OutputTokens: 2600, ContextWindow: opusCtx},
					{ID: "e3b84e0f", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 30_000, CostUSD: 0.0440, InputTokens: 68000, OutputTokens: 3000, ContextWindow: opusCtx},
					{ID: "0a5396c2", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 28_000, CostUSD: 0.0380, InputTokens: 95000, OutputTokens: 2800, ContextWindow: opusCtx},
					{ID: "bf480c75", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 34_000, CostUSD: 0.0420, InputTokens: 120000, OutputTokens: 3200, ContextWindow: opusCtx},
					{ID: "adb98af3", NodeType: "tool_call", AgentName: "bash", Model: "claude-opus-4-6", DurationMS: 28_000, CostUSD: 0.0320, InputTokens: 145000, OutputTokens: 2400, ContextWindow: opusCtx},
				},
			},

			// Phase 3 marker
			{ID: "d4h3mark", NodeType: "marker", AgentName: "phase-3"},

			// Phase 3: extract (haiku, ~2.5m, context 15K→105K)
			{
				ID: "599a8bad", NodeType: "phase", AgentName: "extract",
				Model: "claude-haiku-4-5-20251001", DurationMS: 150_000, CostUSD: 0.0820,
				InputTokens: 15000, OutputTokens: 8200, ContextWindow: haikuCtx,
				Children: []*Node{
					{ID: "b176b271", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 22_000, CostUSD: 0.0110, InputTokens: 15000, OutputTokens: 1200, ContextWindow: haikuCtx},
					{ID: "6b008305", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 26_000, CostUSD: 0.0140, InputTokens: 32000, OutputTokens: 1600, ContextWindow: haikuCtx},
					{ID: "c04e701f", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 28_000, CostUSD: 0.0160, InputTokens: 55000, OutputTokens: 2000, ContextWindow: haikuCtx},
					{ID: "8853a537", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 24_000, CostUSD: 0.0150, InputTokens: 72000, OutputTokens: 1800, ContextWindow: haikuCtx},
					{ID: "01fd2345", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 26_000, CostUSD: 0.0140, InputTokens: 88000, OutputTokens: 1500, ContextWindow: haikuCtx},
					{ID: "6b21252a", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 24_000, CostUSD: 0.0120, InputTokens: 105000, OutputTokens: 1400, ContextWindow: haikuCtx},
				},
			},

			// Phase 4 marker
			{ID: "e5i4mark", NodeType: "marker", AgentName: "phase-4"},

			// Phase 4: ranking (haiku, ~2m, context 10K→80K)
			{
				ID: "bb9bb466", NodeType: "phase", AgentName: "ranking",
				Model: "claude-haiku-4-5-20251001", DurationMS: 120_000, CostUSD: 0.0580,
				InputTokens: 10000, OutputTokens: 5600, ContextWindow: haikuCtx,
				Children: []*Node{
					{ID: "fd0babee", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 18_000, CostUSD: 0.0080, InputTokens: 10000, OutputTokens: 900, ContextWindow: haikuCtx},
					{ID: "ba4f8ae0", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 22_000, CostUSD: 0.0100, InputTokens: 22000, OutputTokens: 1200, ContextWindow: haikuCtx},
					{ID: "d48dde82", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 20_000, CostUSD: 0.0110, InputTokens: 38000, OutputTokens: 1400, ContextWindow: haikuCtx},
					{ID: "a1c3e9f7", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 22_000, CostUSD: 0.0100, InputTokens: 55000, OutputTokens: 1100, ContextWindow: haikuCtx},
					{ID: "7e2b4d06", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 20_000, CostUSD: 0.0100, InputTokens: 68000, OutputTokens: 1000, ContextWindow: haikuCtx},
					{ID: "e5f4a1b2", NodeType: "tool_call", AgentName: "bash", Model: "claude-haiku-4-5-20251001", DurationMS: 18_000, CostUSD: 0.0090, InputTokens: 80000, OutputTokens: 900, ContextWindow: haikuCtx},
				},
			},
		},
	}
}
