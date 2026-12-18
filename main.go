package main

import "fmt"

func main() {
	jobs := make([]Job, 0, 10)
	for i := 0; i < 10; i++ {
		jobs = append(jobs, Job{
			ID:    i,
			Input: i,
		})
	}
	results := RunSerial(jobs)
	for _, result := range results {
		fmt.Printf("job %d,result:%d\n", result.JobID, result.Output)
	}
}
