package genopenapi

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGrpcGateway012SourceContract(t *testing.T) {
    source, err := os.ReadFile("template.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(meth.Bindings) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(meth.Bindings) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
