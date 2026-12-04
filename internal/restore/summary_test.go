package restore

import (
	"fmt"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

func TestExtractiveSummaryClearsTheBar(t *testing.T) {
	samples := make([]Sample, 0, 20)
	for i := 0; i < 20; i++ {
		fact := fmt.Sprintf("fact-%02d", i)
		samples = append(samples, Sample{
			Facts: []string{fact},
			Session: model.Session{Messages: []model.Message{{
				Role: "user",
				Parts: []model.Part{
					{Kind: "thinking", Text: "not a fact"},
					{Kind: "text", Text: "please remember " + fact},
				},
			}}},
		})
	}
	rate := FactRate(samples)
	if !SummaryEnabled(rate) {
		t.Fatalf("rate %v", rate)
	}
	if SummaryEnabled(0.89) {
		t.Fatal("low rate enabled")
	}
}
