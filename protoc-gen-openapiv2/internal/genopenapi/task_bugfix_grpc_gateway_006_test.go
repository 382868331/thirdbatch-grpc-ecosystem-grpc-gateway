package genopenapi

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway006SourceContract(t *testing.T) {
    source, err := os.ReadFile("template.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "required = !field.GetProto3Optional() && field.OneofIndex == nil") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "required = !field.GetProto3Optional() && field.OneofIndex != nil") {
        t.Fatalf("mutated source contract is still present")
    }
}
