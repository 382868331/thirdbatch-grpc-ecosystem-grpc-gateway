package genopenapi

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway017SourceContract(t *testing.T) {
    source, err := os.ReadFile("template.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if existingTag.ExternalDocs == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && existingTag.ExternalDocs == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
