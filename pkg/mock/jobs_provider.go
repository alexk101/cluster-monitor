package mock

import (
	"fmt"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/testutil"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// JobsProvider provides mock job information for the main menu
type JobsProvider struct {
	dataGen *testutil.DataGenerator
	jobs    []types.JobInfo
}

// NewMockJobsProvider creates a new mock jobs provider
func NewMockJobsProvider() *JobsProvider {
	provider := &JobsProvider{
		dataGen: testutil.NewDataGenerator(),
	}

	// Generate some realistic mock jobs
	provider.generateMockJobs()

	return provider
}

// generateMockJobs creates a set of realistic mock jobs
func (p *JobsProvider) generateMockJobs() {
	now := time.Now()

	p.jobs = []types.JobInfo{
		{
			JobID:      12345,
			Name:       "ml_training",
			Command:    "python train.py --model resnet50 --epochs 100",
			State:      types.JobStateRunning,
			NodeCount:  4,
			Runtime:    2*time.Hour + 30*time.Minute,
			StartTime:  now.Add(-2*time.Hour - 30*time.Minute),
			SubmitTime: now.Add(-2*time.Hour - 35*time.Minute),
			Nodes:      []string{"frontier001", "frontier002", "frontier003", "frontier004"},
			Status:     types.JobStatusHealthy,
		},
		{
			JobID:      67890,
			Name:       "inference_batch",
			Command:    "python inference.py --batch-size 64 --input /data/test",
			State:      types.JobStateRunning,
			NodeCount:  2,
			Runtime:    45 * time.Minute,
			StartTime:  now.Add(-45 * time.Minute),
			SubmitTime: now.Add(-50 * time.Minute),
			Nodes:      []string{"frontier005", "frontier006"},
			Status:     types.JobStatusWarning,
		},
		{
			JobID:      11111,
			Name:       "data_preprocessing",
			Command:    "python preprocess.py --dataset imagenet --workers 32",
			State:      types.JobStatePending,
			NodeCount:  1,
			QueueTime:  15 * time.Minute,
			SubmitTime: now.Add(-15 * time.Minute),
			Nodes:      []string{},
			Status:     types.JobStatusUnknown,
		},
		{
			JobID:      22222,
			Name:       "simulation",
			Command:    "mpirun -np 64 ./simulation --config config.yaml",
			State:      types.JobStateRunning,
			NodeCount:  8,
			Runtime:    6*time.Hour + 15*time.Minute,
			StartTime:  now.Add(-6*time.Hour - 15*time.Minute),
			SubmitTime: now.Add(-6*time.Hour - 20*time.Minute),
			Nodes:      p.dataGen.GenerateNodeNames(8, "compute"),
			Status:     types.JobStatusCritical,
		},
		{
			JobID:      33333,
			Name:       "benchmark",
			Command:    "./gpu_benchmark --iterations 1000",
			State:      types.JobStateCompleted,
			NodeCount:  2,
			Runtime:    1*time.Hour + 20*time.Minute,
			StartTime:  now.Add(-3 * time.Hour),
			SubmitTime: now.Add(-3*time.Hour - 5*time.Minute),
			Nodes:      []string{"frontier007", "frontier008"},
			Status:     types.JobStatusHealthy,
		},
		{
			JobID:      44444,
			Name:       "failed_job",
			Command:    "python broken_script.py",
			State:      types.JobStateFailed,
			NodeCount:  1,
			Runtime:    5 * time.Minute,
			StartTime:  now.Add(-2 * time.Hour),
			SubmitTime: now.Add(-2*time.Hour - 1*time.Minute),
			Nodes:      []string{"frontier009"},
			Status:     types.JobStatusCritical,
		},
	}
}

// GetUserJobs returns all jobs for the current user
func (p *JobsProvider) GetUserJobs() ([]types.JobInfo, error) {
	// Simulate occasional failures
	if p.dataGen.Float64() < 0.05 { // 5% chance of failure
		return nil, fmt.Errorf("failed to connect to Slurm controller")
	}

	// Update running job runtimes
	now := time.Now()
	for i := range p.jobs {
		if p.jobs[i].State == types.JobStateRunning {
			p.jobs[i].Runtime = now.Sub(p.jobs[i].StartTime)
		} else if p.jobs[i].State == types.JobStatePending {
			p.jobs[i].QueueTime = now.Sub(p.jobs[i].SubmitTime)
		}
	}

	return p.jobs, nil
}

// GetJobDetails returns detailed information for a specific job
func (p *JobsProvider) GetJobDetails(jobID uint32) (types.JobInfo, error) {
	for _, job := range p.jobs {
		if job.JobID == jobID {
			return job, nil
		}
	}

	return types.JobInfo{}, fmt.Errorf("job %d not found", jobID)
}

// AddJob adds a new mock job (useful for testing)
func (p *JobsProvider) AddJob(job types.JobInfo) {
	p.jobs = append(p.jobs, job)
}

// RemoveJob removes a mock job
func (p *JobsProvider) RemoveJob(jobID uint32) {
	for i, job := range p.jobs {
		if job.JobID == jobID {
			p.jobs = append(p.jobs[:i], p.jobs[i+1:]...)
			break
		}
	}
}

// UpdateJobStatus updates the status of a job (for simulating changes)
func (p *JobsProvider) UpdateJobStatus(jobID uint32, status types.JobStatus) {
	for i := range p.jobs {
		if p.jobs[i].JobID == jobID {
			p.jobs[i].Status = status
			break
		}
	}
}

// SimulateJobStateChanges simulates jobs changing state over time
func (p *JobsProvider) SimulateJobStateChanges() {
	for i := range p.jobs {
		job := &p.jobs[i]

		// Simulate some state transitions
		switch job.State {
		case types.JobStatePending:
			// 10% chance of starting
			if p.dataGen.Float64() < 0.1 {
				job.State = types.JobStateRunning
				job.StartTime = time.Now()
				job.Runtime = 0
				// Assign nodes
				if len(job.Nodes) == 0 {
					job.Nodes = p.dataGen.GenerateNodeNames(job.NodeCount, "frontier")
				}
			}

		case types.JobStateRunning:
			// Small chance of completion or failure
			if p.dataGen.Float64() < 0.02 { // 2% chance
				if p.dataGen.Float64() < 0.8 { // 80% complete successfully
					job.State = types.JobStateCompleted
				} else {
					job.State = types.JobStateFailed
				}
			}

			// Simulate status changes for running jobs
			if p.dataGen.Float64() < 0.1 { // 10% chance of status change
				statuses := []types.JobStatus{
					types.JobStatusHealthy,
					types.JobStatusWarning,
					types.JobStatusCritical,
				}
				job.Status = statuses[int(p.dataGen.Float64()*float64(len(statuses)))]
			}
		}
	}
}
