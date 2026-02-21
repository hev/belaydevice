package trace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadFile(t *testing.T) {
	// Create a sample node and write it to a temp file.
	original := &Node{
		ID:       "abc12345",
		NodeType: "trace",
		Children: []*Node{
			{ID: "m1", NodeType: "marker", AgentName: "phase-0"},
			{
				ID: "def67890", NodeType: "phase", AgentName: "discovery",
				Model: "claude-opus-4-6", DurationMS: 30000, CostUSD: 0.05,
				InputTokens: 8000, OutputTokens: 2000, ContextWindow: 200000,
				Children: []*Node{
					{ID: "tc1", NodeType: "tool_call", AgentName: "bash",
						Model: "claude-opus-4-6", DurationMS: 5000, CostUSD: 0.01,
						InputTokens: 8000, OutputTokens: 1000, ContextWindow: 200000},
				},
			},
		},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "test-trace.json")

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	// Read it back.
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != original.ID {
		t.Errorf("ID = %q, want %q", got.ID, original.ID)
	}
	if got.NodeType != "trace" {
		t.Errorf("NodeType = %q, want %q", got.NodeType, "trace")
	}
	if len(got.Children) != 2 {
		t.Fatalf("len(Children) = %d, want 2", len(got.Children))
	}

	marker := got.Children[0]
	if marker.NodeType != "marker" {
		t.Errorf("Children[0].NodeType = %q, want %q", marker.NodeType, "marker")
	}

	phase := got.Children[1]
	if phase.AgentName != "discovery" {
		t.Errorf("Children[1].AgentName = %q, want %q", phase.AgentName, "discovery")
	}
	if phase.CostUSD != 0.05 {
		t.Errorf("Children[1].CostUSD = %f, want 0.05", phase.CostUSD)
	}
	if len(phase.Children) != 1 {
		t.Fatalf("Children[1].Children len = %d, want 1", len(phase.Children))
	}
	if phase.Children[0].AgentName != "bash" {
		t.Errorf("tool_call AgentName = %q, want %q", phase.Children[0].AgentName, "bash")
	}
}

func TestReadFile_NotFound(t *testing.T) {
	_, err := ReadFile("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestReadFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := ReadFile(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestReadLatest(t *testing.T) {
	dir := t.TempDir()

	// Write two trace files with different mod times.
	older := &Node{ID: "older", NodeType: "trace"}
	newer := &Node{ID: "newer", NodeType: "trace"}

	writeJSON := func(name string, node *Node) {
		data, _ := json.Marshal(node)
		os.WriteFile(filepath.Join(dir, name), data, 0o644)
	}

	writeJSON("trace-old.json", older)

	// Ensure the second file has a later mod time.
	time.Sleep(50 * time.Millisecond)
	writeJSON("trace-new.json", newer)

	got, err := ReadLatest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "newer" {
		t.Errorf("ReadLatest returned ID = %q, want %q", got.ID, "newer")
	}
}

func TestReadLatest_IgnoresNonJSON(t *testing.T) {
	dir := t.TempDir()

	// Write a non-JSON file and one JSON file.
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not a trace"), 0o644)

	node := &Node{ID: "only", NodeType: "trace"}
	data, _ := json.Marshal(node)
	os.WriteFile(filepath.Join(dir, "trace.json"), data, 0o644)

	got, err := ReadLatest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "only" {
		t.Errorf("ReadLatest returned ID = %q, want %q", got.ID, "only")
	}
}

func TestReadLatest_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	_, err := ReadLatest(dir)
	if err == nil {
		t.Fatal("expected error for empty directory")
	}
}

func TestReadLatest_NonexistentDir(t *testing.T) {
	_, err := ReadLatest("/nonexistent/dir")
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

func TestRoundTrip_SampleTree(t *testing.T) {
	// Verify that SampleTree() round-trips through JSON serialization.
	original := SampleTree()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sample.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// Verify key properties survived the round-trip.
	if got.ID != original.ID {
		t.Errorf("root ID = %q, want %q", got.ID, original.ID)
	}
	if got.NodeType != "trace" {
		t.Errorf("root NodeType = %q, want %q", got.NodeType, "trace")
	}
	if len(got.Children) != len(original.Children) {
		t.Fatalf("root children = %d, want %d", len(got.Children), len(original.Children))
	}

	// Check total cost matches.
	if gotCost, origCost := got.TotalCost(), original.TotalCost(); gotCost != origCost {
		t.Errorf("TotalCost = %f, want %f", gotCost, origCost)
	}

	// Check total tokens match.
	if gotIn, origIn := got.TotalInputTokens(), original.TotalInputTokens(); gotIn != origIn {
		t.Errorf("TotalInputTokens = %d, want %d", gotIn, origIn)
	}
}
