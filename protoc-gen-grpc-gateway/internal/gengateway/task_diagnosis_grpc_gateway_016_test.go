package gengateway

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGrpcGateway016SourceContract(t *testing.T) {
    source, err := os.ReadFile("generator.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(m.Bindings) == 0 ||") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(m.Bindings) != 0 ||") {
        t.Fatalf("mutated source contract is still present")
    }
}
