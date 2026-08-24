package runtime

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGrpcGateway004SourceContract(t *testing.T) {
    source, err := os.ReadFile("mux.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if fn == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && fn == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
