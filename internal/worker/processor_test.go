package worker

import (
	"context"
	"testing"

	"github.com/yourusername/emailworker/internal/db"
	"github.com/yourusername/emailworker/internal/dbtest"
	"github.com/yourusername/emailworker/internal/tasks"
)

// A task for a job that is no longer pending must be acknowledged without
// changing the job or touching any recipient (i.e. no email attempted).
func TestHandleEmailBatch_SkipsNonPendingJob(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()

	// Port 1 on loopback refuses connections: any send attempt would fail
	// and be recorded as attempts > 0 on the recipient row.
	p := &Processor{db: pool, smtpHost: "127.0.0.1", smtpPort: "1", smtpFrom: "test@example.invalid"}

	for _, status := range []string{"cancelled", "processing", "done", "failed"} {
		t.Run(status, func(t *testing.T) {
			job, err := db.CreateJobWithRecipients(ctx, pool, "", "test.csv",
				[]db.JobRecipientInput{{Email: "a@example.invalid", Data: map[string]string{"email": "a@example.invalid"}}})
			if err != nil {
				t.Fatalf("create job: %v", err)
			}
			if _, err := db.UpdateJobStatus(ctx, pool, job.ID, status, nil); err != nil {
				t.Fatalf("set status: %v", err)
			}

			task, err := tasks.NewEmailBatchTask(job.ID, job.CSVPath, job.WebhookURL)
			if err != nil {
				t.Fatalf("build task: %v", err)
			}
			if err := p.handleEmailBatch(ctx, task); err != nil {
				t.Fatalf("handleEmailBatch: %v", err)
			}

			got, err := db.GetJobByID(ctx, pool, job.ID)
			if err != nil {
				t.Fatalf("get job: %v", err)
			}
			if got.Status != status {
				t.Fatalf("job status = %q, want %q", got.Status, status)
			}

			recipients, err := db.GetJobRecipientsByJobID(ctx, pool, job.ID)
			if err != nil {
				t.Fatalf("get recipients: %v", err)
			}
			for _, r := range recipients {
				if r.Status != "pending" || r.Attempts != 0 {
					t.Fatalf("recipient touched: status=%q attempts=%d", r.Status, r.Attempts)
				}
			}
		})
	}
}
