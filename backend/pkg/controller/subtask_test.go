package controller

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"crawlagi/pkg/database"
	"crawlagi/pkg/providers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wallClockFakeQuerier fails its writes once the context is done, the way pgx does.
type wallClockFakeQuerier struct {
	database.Querier

	startedAt sql.NullTime
	statuses  []database.UpdateSubtaskStatusParams
	results   []string
}

func (q *wallClockFakeQuerier) MarkSubtaskStarted(
	ctx context.Context, arg database.MarkSubtaskStartedParams,
) (database.Subtask, error) {
	if err := ctx.Err(); err != nil {
		return database.Subtask{}, err
	}
	if !q.startedAt.Valid {
		q.startedAt = sql.NullTime{Time: arg.StartedAt, Valid: true}
	}

	return database.Subtask{ID: arg.ID, StartedAt: q.startedAt}, nil
}

func (q *wallClockFakeQuerier) UpdateSubtaskStatus(
	ctx context.Context, arg database.UpdateSubtaskStatusParams,
) (database.Subtask, error) {
	if err := ctx.Err(); err != nil {
		return database.Subtask{}, err
	}
	q.statuses = append(q.statuses, arg)

	return database.Subtask{ID: arg.ID, Status: arg.Status}, nil
}

func (q *wallClockFakeQuerier) UpdateSubtaskResult(
	ctx context.Context, arg database.UpdateSubtaskResultParams,
) (database.Subtask, error) {
	if err := ctx.Err(); err != nil {
		return database.Subtask{}, err
	}
	q.results = append(q.results, arg.Result)

	return database.Subtask{ID: arg.ID, Result: arg.Result}, nil
}

// wallClockFakeProvider blocks inside the subtask chain until its context ends and
// records the context every consistency pass receives.
type wallClockFakeProvider struct {
	providers.FlowProvider

	mx                  sync.Mutex
	consistencyContexts []error
	agentRuns           int
}

func (p *wallClockFakeProvider) EnsureChainConsistency(ctx context.Context, _ int64) error {
	p.mx.Lock()
	p.consistencyContexts = append(p.consistencyContexts, ctx.Err())
	p.mx.Unlock()

	return ctx.Err()
}

func (p *wallClockFakeProvider) PerformAgentChain(
	ctx context.Context, _, _, _ int64,
) (providers.PerformResult, error) {
	p.mx.Lock()
	p.agentRuns++
	p.mx.Unlock()

	<-ctx.Done()

	return providers.PerformResultError, ctx.Err()
}

func (p *wallClockFakeProvider) recorded() (int, []error) {
	p.mx.Lock()
	defer p.mx.Unlock()

	return p.agentRuns, append([]error(nil), p.consistencyContexts...)
}

type wallClockFakeUpdater struct {
	statuses []database.TaskStatus
}

func (u *wallClockFakeUpdater) SetStatus(ctx context.Context, status database.TaskStatus) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	u.statuses = append(u.statuses, status)

	return nil
}

func TestSubtask_Run_StopsAtTheWallClockAndLeavesTheTaskOpen(t *testing.T) {
	t.Setenv(subtaskWallClockEnv, "25ms")

	q := &wallClockFakeQuerier{}
	prov := &wallClockFakeProvider{}
	updater := &wallClockFakeUpdater{}
	worker := &subtaskWorker{
		mx:      &sync.RWMutex{},
		updater: updater,
		subtaskCtx: &SubtaskContext{
			MsgChainID: 9,
			SubtaskID:  4,
			TaskContext: TaskContext{
				TaskID: 3,
				FlowContext: FlowContext{
					DB:       q,
					FlowID:   7,
					Provider: prov,
				},
			},
		},
	}

	err := worker.Run(context.Background())

	require.NoError(t, err, "a stopped subtask must not abort the task that owns it")
	assert.True(t, worker.IsCompleted())
	assert.Equal(t, []database.UpdateSubtaskStatusParams{
		{Status: database.SubtaskStatusRunning, ID: 4},
		{Status: database.SubtaskStatusFailed, ID: 4},
	}, q.statuses)
	require.Len(t, q.results, 1)
	assert.Equal(t, "subtask stopped after 25ms wall clock; partial results kept", q.results[0])
	require.Equal(t, []database.TaskStatus{database.TaskStatusRunning}, updater.statuses,
		"stopping one subtask must not mark its task failed")

	runs, consistency := prov.recorded()
	assert.Equal(t, 1, runs)
	require.Len(t, consistency, 2, "the chain is closed before the run and again after it is stopped")
	assert.NoError(t, consistency[0])
	assert.NoError(t, consistency[1], "the closing consistency pass must run on a live context")
}

// wallClockRecordingProvider records the deadline of the chain it was given and
// finishes at once, so a test can assert the remaining budget without waiting.
type wallClockRecordingProvider struct {
	providers.FlowProvider

	mx          sync.Mutex
	deadline    time.Time
	hasDeadline bool
	agentRuns   int
}

func (p *wallClockRecordingProvider) EnsureChainConsistency(context.Context, int64) error {
	return nil
}

func (p *wallClockRecordingProvider) PerformAgentChain(
	ctx context.Context, _, _, _ int64,
) (providers.PerformResult, error) {
	p.mx.Lock()
	p.agentRuns++
	p.deadline, p.hasDeadline = ctx.Deadline()
	p.mx.Unlock()

	return providers.PerformResultDone, nil
}

func newWallClockSubtaskWorker(q database.Querier, prov providers.FlowProvider) *subtaskWorker {
	return &subtaskWorker{
		mx:      &sync.RWMutex{},
		updater: &wallClockFakeUpdater{},
		subtaskCtx: &SubtaskContext{
			MsgChainID: 9,
			SubtaskID:  4,
			TaskContext: TaskContext{
				TaskID: 3,
				FlowContext: FlowContext{
					DB:       q,
					FlowID:   7,
					Provider: prov,
				},
			},
		},
	}
}

func TestSubtask_Run_SpendsThePersistedStartInsteadOfStartingAFreshBudget(t *testing.T) {
	t.Setenv(subtaskWallClockEnv, "1h")
	startedAt := time.Now().Add(-50 * time.Minute)
	q := &wallClockFakeQuerier{startedAt: sql.NullTime{Time: startedAt, Valid: true}}
	prov := &wallClockRecordingProvider{}
	worker := newWallClockSubtaskWorker(q, prov)

	require.NoError(t, worker.Run(t.Context()))

	prov.mx.Lock()
	defer prov.mx.Unlock()
	require.True(t, prov.hasDeadline, "the subtask chain must run under its persisted deadline")
	assert.WithinDuration(t, startedAt.Add(time.Hour), prov.deadline, 2*time.Second,
		"the deadline must be the persisted start plus the wall clock")
	assert.Less(t, time.Until(prov.deadline), 15*time.Minute,
		"a reload must not hand out a fresh hour")
	assert.Equal(t, 1, prov.agentRuns)
}

func TestSubtask_Run_StopsBeforeTheAgentChainWhenThePersistedBudgetIsSpent(t *testing.T) {
	t.Setenv(subtaskWallClockEnv, "1h")
	q := &wallClockFakeQuerier{startedAt: sql.NullTime{Time: time.Now().Add(-2 * time.Hour), Valid: true}}
	prov := &wallClockRecordingProvider{}
	worker := newWallClockSubtaskWorker(q, prov)

	require.NoError(t, worker.Run(t.Context()))

	prov.mx.Lock()
	runs := prov.agentRuns
	prov.mx.Unlock()
	assert.Equal(t, 0, runs, "an expired subtask must not start another agent chain")
	assert.True(t, worker.IsCompleted())
	require.Len(t, q.results, 1)
	assert.Equal(t, "subtask stopped after 1h0m0s wall clock; partial results kept", q.results[0])
	assert.Equal(t, []database.UpdateSubtaskStatusParams{
		{Status: database.SubtaskStatusRunning, ID: 4},
		{Status: database.SubtaskStatusFailed, ID: 4},
	}, q.statuses)
}
