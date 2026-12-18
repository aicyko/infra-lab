package main

type Job struct {
	ID    int
	Input int
}

type Result struct {
	JobID  int
	Output int
}

func Execute(job Job) Result {
	return Result{
		JobID:  job.ID,
		Output: job.Input * job.Input,
	}
}

func RunSerial(jobs []Job) []Result {
	results := make([]Result, 0, len(jobs))
	for _, job := range jobs {
		result := Execute(job)
		results = append(results, result)
	}
	return results
}
