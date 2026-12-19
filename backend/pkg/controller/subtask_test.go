package controller

import (
	"context"
	"sync"
	"testing"

	"crawlagi/pkg/database"
	"crawlagi/pkg/providers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wallClockFakeQuerier fails its writes once the context is done, the way pgx does.
type wallClockFakeQuerier struct {
	database.Querier

	statuses []database.UpdateSubtaskStatusParams
	results  []string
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
