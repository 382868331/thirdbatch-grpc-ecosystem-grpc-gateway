package descriptor

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGrpcGateway002SourceContract(t *testing.T) {
    source, err := os.ReadFile("types.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return fmt.Sprintf(\"%s.Set%s\", p.opaqueOwnerExpr(msgExpr), casing.Camel(p[len(p)-1].Name))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return fmt.Sprintf(\"%s.Set%s\", p.opaqueOwnerExpr(msgExpr), casing.Camel(p[len(p)+ 1].Name))") {
        t.Fatalf("mutated source contract is still present")
    }
}
