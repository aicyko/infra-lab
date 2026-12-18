package main

import (
	"testing"
)

func TestRunSerial(t *testing.T) {
	jobs := make([]Job, 0, 10)
	for i := 0; i < 10; i++ {
		jobs = append(jobs, Job{
			ID:    i,
			Input: i,
		})
	}
	results := RunSerial(jobs)

	if len(results) != len(jobs) {
		t.Fatalf(
			"expected %d results, got %d",
			len(jobs),
			len(results),
		)
	}

	for i, job := range jobs {
		result := results[i]
		if result.JobID != job.ID {
			t.Fatalf(
				"expected job ID %d, got %d",
				job.ID,
				result.JobID,
			)
		}

		executed := job.Input * job.Input
		if result.Output != executed {
			t.Fatalf(
				"JobID %d,expected output %d, got %d",
				job.ID,
				executed,
				result.Output,
			)
		}
	}
}
