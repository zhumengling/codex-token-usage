package main

import (
	"context"
	"fmt"
	"testing"
)

func benchmarkSchedulerCandidates(count int) []schedulerAuthCandidate {
	candidates := make([]schedulerAuthCandidate, count)
	for i := range candidates {
		id := fmt.Sprintf("account-%04d", i)
		candidates[i] = schedulerAuthCandidate{
			ID:         id,
			Provider:   "codex",
			Priority:   1,
			Attributes: map[string]string{"auth_index": id, "source": id},
		}
	}
	return candidates
}

func BenchmarkSchedulerHealthyFastPath100Accounts(b *testing.B) {
	resetSchedulerStateForTest()
	globalSchedulerState.setRestricted("codex", false)
	s := &store{}
	globalStore = s
	b.Cleanup(func() {
		s.close()
		globalStore = &store{}
		resetSchedulerStateForTest()
	})
	req := schedulerPickRequest{Provider: "codex", Model: "gpt-5.5", Candidates: benchmarkSchedulerCandidates(100)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.pickAuthOnce(context.Background(), req); err != nil {
			b.Fatal(err)
		}
	}
}
