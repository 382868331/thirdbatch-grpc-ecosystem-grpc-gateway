package genopenapi

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway005SourceContract(t *testing.T) {
    source, err := os.ReadFile("template.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := renderMessagesAsDefinition(messages, s.Definitions, p.reg, customRefs, nil); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := renderMessagesAsDefinition(messages, s.Definitions, p.reg, customRefs, nil); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
