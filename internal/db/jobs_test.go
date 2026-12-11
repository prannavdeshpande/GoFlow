package db_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/emailworker/internal/db"
	"github.com/yourusername/emailworker/internal/dbtest"
)

const (
	concurrentClaimers = 10
	raceIterations     = 50
)

// newJob inserts a job with one recipient and forces it into status.
func newJob(t *testing.T, pool *pgxpool.Pool, status string) *db.Job {
	t.Helper()
	ctx := context.Background()

	job, err := db.CreateJobWithRecipients(ctx, pool, "http://example.invalid/hook", "test.csv",
		[]db.JobRecipientInput{{Email: "a@example.invalid", Data: map[string]string{"email": "a@example.invalid"}}})
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	if status != "pending" {
		if job, err = db.UpdateJobStatus(ctx, pool, job.ID, status, nil); err != nil {
			t.Fatalf("set status %q: %v", status, err)
		}
	}
	return job
}

func jobStatus(t *testing.T, pool *pgxpool.Pool, id string) string {
	t.Helper()
	job, err := db.GetJobByID(context.Background(), pool, id)
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	return job.Status
}

func TestClaimJob_Pending(t *testing.T) {
	pool := dbtest.New(t)
	job := newJob(t, pool, "pending")

	claimed, err := db.ClaimJob(context.Background(), pool, job.ID)
	if err != nil {
		t.Fatalf("ClaimJob: %v", err)
	}
	if claimed.ID != job.ID || claimed.Status != "processing" {
		t.Fatalf("claimed = {ID:%s Status:%s}, want {ID:%s Status:processing}", claimed.ID, claimed.Status, job.ID)
	}
	if got := jobStatus(t, pool, job.ID); got != "processing" {
		t.Fatalf("stored status = %q, want processing", got)
	}
}

func TestClaimJob_NotPending(t *testing.T) {
	pool := dbtest.New(t)

	for _, status := range []string{"cancelled", "processing", "done", "failed"} {
		t.Run(status, func(t *testing.T) {
			job := newJob(t, pool, status)

			claimed, err := db.ClaimJob(context.Background(), pool, job.ID)
			if !errors.Is(err, db.ErrJobNotClaimable) {
				t.Fatalf("ClaimJob err = %v (job %+v), want ErrJobNotClaimable", err, claimed)
			}
			if got := jobStatus(t, pool, job.ID); got != status {
				t.Fatalf("status changed to %q, want %q", got, status)
			}
		})
	}
}

func TestClaimJob_MissingJob(t *testing.T) {
	pool := dbtest.New(t)

	_, err := db.ClaimJob(context.Background(), pool, "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, db.ErrJobNotClaimable) {
		t.Fatalf("ClaimJob err = %v, want ErrJobNotClaimable", err)
	}
}

// A real database error (here: invalid UUID syntax) must surface as an error,
// not be confused with "nothing to claim".
func TestClaimJob_DatabaseErrorIsNotNotClaimable(t *testing.T) {
	pool := dbtest.New(t)

	_, err := db.ClaimJob(context.Background(), pool, "not-a-uuid")
	if err == nil || errors.Is(err, db.ErrJobNotClaimable) {
		t.Fatalf("ClaimJob err = %v, want a database error", err)
	}
}

// Many goroutines released at once race to claim the same pending job.
func TestClaimJob_ConcurrentClaimsExactlyOneWins(t *testing.T) {
	pool := dbtest.New(t)

	for i := 0; i < raceIterations; i++ {
		job := newJob(t, pool, "pending")
		results := runConcurrently(concurrentClaimers, func() error {
			_, err := db.ClaimJob(context.Background(), pool, job.ID)
			return err
		})
		assertOneWinner(t, results, db.ErrJobNotClaimable)
		if got := jobStatus(t, pool, job.ID); got != "processing" {
			t.Fatalf("iteration %d: status = %q, want processing", i, got)
		}
	}
}

// Deterministic contention: hold the row lock in a transaction so every
// claimer is provably blocked on the same row, then release it.
func TestClaimJob_ConcurrentClaimsBlockedOnRowLock(t *testing.T) {
	pool := dbtest.New(t)
	job := newJob(t, pool, "pending")

	claims := make([]func() error, concurrentClaimers)
	for i := range claims {
		claims[i] = func() error {
			_, err := db.ClaimJob(context.Background(), pool, job.ID)
			return err
		}
	}
	results := withRowLocked(t, pool, job.ID, claims...)
	assertOneWinner(t, results, db.ErrJobNotClaimable)
}

// Cancellation and claiming race on the same pending job: exactly one wins,
// and the final status matches the winner.
func TestCancelVersusClaim_ExactlyOneWins(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	wins := map[string]int{}

	for i := 0; i < raceIterations; i++ {
		job := newJob(t, pool, "pending")

		var claimErr, cancelErr error
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); <-start; _, claimErr = db.ClaimJob(ctx, pool, job.ID) }()
		go func() { defer wg.Done(); <-start; _, cancelErr = db.CancelJob(ctx, pool, job.ID) }()
		close(start)
		wg.Wait()

		winner := assertClaimCancelOutcome(t, claimErr, cancelErr)
		wins[winner]++
		if got := jobStatus(t, pool, job.ID); got != winner {
			t.Fatalf("iteration %d: status = %q, want %q", i, got, winner)
		}
	}
	t.Logf("winners over %d iterations: %v", raceIterations, wins)
}

// Both operations are provably queued on the row lock before either runs.
func TestCancelVersusClaim_BlockedOnRowLock(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	job := newJob(t, pool, "pending")

	results := withRowLocked(t, pool, job.ID,
		func() error { _, err := db.ClaimJob(ctx, pool, job.ID); return err },
		func() error { _, err := db.CancelJob(ctx, pool, job.ID); return err },
	)

	winner := assertClaimCancelOutcome(t, results[0], results[1])
	if got := jobStatus(t, pool, job.ID); got != winner {
		t.Fatalf("status = %q, want %q", got, winner)
	}
}

// assertClaimCancelOutcome checks exactly one of claim/cancel succeeded and
// the loser got its "not pending" error. It returns the resulting status.
func assertClaimCancelOutcome(t *testing.T, claimErr, cancelErr error) string {
	t.Helper()
	switch {
	case claimErr == nil && errors.Is(cancelErr, db.ErrNotFound):
		return "processing"
	case cancelErr == nil && errors.Is(claimErr, db.ErrJobNotClaimable):
		return "cancelled"
	default:
		t.Fatalf("want exactly one success; claimErr=%v cancelErr=%v", claimErr, cancelErr)
		return ""
	}
}

// runConcurrently starts n goroutines, releases them together, and collects results.
func runConcurrently(n int, fn func() error) []error {
	results := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = fn()
		}(i)
	}
	close(start)
	wg.Wait()
	return results
}

// withRowLocked locks the job row in an open transaction, runs each fn in its
// own goroutine, waits until all of them are blocked on that lock in
// PostgreSQL, then commits so they contend for the row at the same moment.
func withRowLocked(t *testing.T, pool *pgxpool.Pool, jobID string, fns ...func() error) []error {
	t.Helper()
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT 1 FROM jobs WHERE id = $1 FOR UPDATE", jobID); err != nil {
		t.Fatalf("lock row: %v", err)
	}

	results := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func(i int, fn func() error) { defer wg.Done(); results[i] = fn() }(i, fn)
	}

	waitForLockWaiters(t, pool, len(fns))
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	wg.Wait()
	return results
}

// waitForLockWaiters polls until n sessions are waiting on a lock while
// running an UPDATE against jobs.
func waitForLockWaiters(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	const q = `
		SELECT COUNT(*) FROM pg_stat_activity
		WHERE datname = current_database()
		  AND pid <> pg_backend_pid()
		  AND wait_event_type = 'Lock'
		  AND query LIKE '%UPDATE jobs SET status%'`

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(context.Background(), q).Scan(&waiting); err != nil {
			t.Fatalf("poll lock waiters: %v", err)
		}
		if waiting >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d of %d sessions blocked on the row lock", waiting, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func assertOneWinner(t *testing.T, results []error, loserErr error) {
	t.Helper()
	wins := 0
	for _, err := range results {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, loserErr):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if wins != 1 {
		t.Fatalf("successful operations = %d, want exactly 1", wins)
	}
}
