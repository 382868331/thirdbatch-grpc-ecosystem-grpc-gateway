package runtime

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway007SourceContract(t *testing.T) {
    source, err := os.ReadFile("pattern.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "n := len(stack) - 1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "n := len(stack) + 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
