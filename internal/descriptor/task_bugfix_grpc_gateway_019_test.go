package descriptor

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway019SourceContract(t *testing.T) {
    source, err := os.ReadFile("types.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return f.Syntax == nil || f.GetSyntax() == \"proto2\"") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return f.Syntax == nil && f.GetSyntax() == \"proto2\"") {
        t.Fatalf("mutated source contract is still present")
    }
}
