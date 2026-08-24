package genopenapi

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway014SourceContract(t *testing.T) {
    source, err := os.ReadFile("comments.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if comment == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if comment != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
