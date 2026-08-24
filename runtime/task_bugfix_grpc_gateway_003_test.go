package runtime

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway003SourceContract(t *testing.T) {
    source, err := os.ReadFile("pattern.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "stack++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "stack--") {
        t.Fatalf("mutated source contract is still present")
    }
}
