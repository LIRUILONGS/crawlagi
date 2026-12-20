package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"crawlagi/pkg/config"
	"crawlagi/pkg/database"
	"crawlagi/pkg/docker"
	"crawlagi/pkg/graph/subscriptions"
	"crawlagi/pkg/graphiti"
	obs "crawlagi/pkg/observability"
	"crawlagi/pkg/providers"
	"crawlagi/pkg/providers/embeddings"
	"crawlagi/pkg/providers/provider"
	"crawlagi/pkg/templates"
	"crawlagi/pkg/tools"

	mobycontainer "github.com/moby/moby/api/types/container"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type scriptedTasks struct {
	TaskController

	tasks       []TaskWorker
	createTask  TaskWorker
	createErr   error
	createDelay time.Duration
	createGate  chan struct{}
}

func (c *scriptedTasks) ListTasks(context.Context) []TaskWorker { return c.tasks }

func (c *scriptedTasks) CreateTask(context.Context, string, FlowUpdater) (TaskWorker, error) {
	if c.createGate != nil {
		<-c.createGate
	}
	time.Sleep(c.createDelay)
	if c.createTask != nil {
		return c.createTask, nil
	}

	return nil, c.createErr
}

// scriptedTask is task 11: its write-up blocks until cancelled unless answer is set, and Finish reports the flow waiting.
type scriptedTask struct {
	TaskWorker

	isWaiting bool
	inputErr  error
	runErr    error
	answer    error
	updater   FlowUpdater
	running   chan struct{}
	started   chan struct{}

	runOnce    sync.Once
	reportOnce sync.Once
	mx         sync.Mutex
	err        error
}

func (t *scriptedTask) GetTaskID() int64                          { return 11 }
func (t *scriptedTask) GetTitle() string                          { return "scan the host" }
func (t *scriptedTask) IsCompleted() bool                         { return false }
func (t *scriptedTask) IsWaiting() bool                           { return t.isWaiting }
func (t *scriptedTask) PutInput(context.Context, string) error    { return t.inputErr }
func (t *scriptedTask) GetResult(context.Context) (string, error) { return "", nil }
func (t *scriptedTask) GetStatus(context.Context) (database.TaskStatus, error) {
	return database.TaskStatusWaiting, nil
}

func (t *scriptedTask) Finish(ctx context.Context) error {
	return t.updater.SetStatus(ctx, database.FlowStatusWaiting)
}

func (t *scriptedTask) Run(context.Context) error {
	if t.running != nil {
		t.runOnce.Do(func() { close(t.running) })
	}

	return t.runErr
}

func (t *scriptedTask) Report(ctx context.Context) error {
	t.reportOnce.Do(func() { close(t.started) })
	if t.answer != nil {
		return t.answer
	}

	<-ctx.Done()

	t.mx.Lock()
	defer t.mx.Unlock()
	t.err = ctx.Err()

	return t.err
}

func (t *scriptedTask) reportErr() error {
	t.mx.Lock()
	defer t.mx.Unlock()

	return t.err
}

type flowDeadlineTask struct {
	scriptedTask

	seen context.Context
}

func (t *flowDeadlineTask) Run(ctx context.Context) error {
	t.seen = ctx

	return nil
}

func TestFlow_ExecTask_AttachesTheFlowWallClock(t *testing.T) {
	t.Setenv(flowWallClockEnv, "1h")
	started := time.Now()
	q := &createFakeQuerier{flow: database.Flow{ID: reservedFlowID}}
	task := &flowDeadlineTask{}
	fw := &flowWorker{
		ctx:     t.Context(),
		logger:  logrus.WithField("component", "test"),
		flowCtx: &FlowContext{DB: q, FlowID: reservedFlowID},
	}

	require.NoError(t, fw.execTask(t.Context(), "run", "input", task))

	deadline, ok := task.seen.Value(flowWallClockDeadlineKey{}).(time.Time)
	require.True(t, ok, "the task must see a flow wall-clock deadline")
	assert.WithinDuration(t, started.Add(time.Hour), deadline, 5*time.Second)
	require.True(t, q.flow.WallClockDeadline.Valid, "the deadline must be persisted on the flow row")
	assert.Equal(t, deadline, q.flow.WallClockDeadline.Time)
}

func TestFlow_ExecTask_ReusesThePersistedWallClockDeadline(t *testing.T) {
	t.Setenv(flowWallClockEnv, "1h")
	persisted := time.Now().Add(15 * time.Minute).Truncate(time.Second)
	q := &createFakeQuerier{flow: database.Flow{
		ID:                reservedFlowID,
		WallClockDeadline: sql.NullTime{Time: persisted, Valid: true},
	}}
	task := &flowDeadlineTask{}
	fw := &flowWorker{
		ctx:     t.Context(),
		logger:  logrus.WithField("component", "test"),
		flowCtx: &FlowContext{DB: q, FlowID: reservedFlowID},
	}

	require.NoError(t, fw.execTask(t.Context(), "run", "input", task))

	deadline, ok := task.seen.Value(flowWallClockDeadlineKey{}).(time.Time)
	require.True(t, ok, "the task must see the persisted flow wall-clock deadline")
	assert.Equal(t, persisted, deadline, "a reload must keep the stored deadline instead of starting a fresh hour")
}

func TestFlow_SetStatus_ClearsTheWallClockWhenTheFlowLeavesRunning(t *testing.T) {
	q := &createFakeQuerier{flow: database.Flow{
		ID:                reservedFlowID,
		Status:            database.FlowStatusRunning,
		WallClockDeadline: sql.NullTime{Time: time.Now().Add(time.Hour), Valid: true},
	}}
	fw := &flowWorker{
		logger: logrus.WithField("component", "test"),
		flowCtx: &FlowContext{
			DB:        q,
			FlowID:    reservedFlowID,
			Publisher: &cascadeFakePublisher{},
		},
	}

	require.NoError(t, fw.SetStatus(t.Context(), database.FlowStatusWaiting))
	assert.False(t, q.flow.WallClockDeadline.Valid, "waiting time must not stay inside the flow budget")
}

func startScriptedFlowWorker(t *testing.T, tc TaskController) (*flowWorker, *createFakeQuerier) {
	t.Helper()

	return startScriptedFlowWorkerWithExecutor(t, tc, nil)
}

func startScriptedFlowWorkerWithExecutor(
	t *testing.T,
	tc TaskController,
	executor tools.FlowToolsExecutor,
) (*flowWorker, *createFakeQuerier) {
	t.Helper()

	q := &createFakeQuerier{flow: database.Flow{ID: reservedFlowID, Status: database.FlowStatusWaiting}}
	pub := &cascadeFakePublisher{}
	ctx, cancel := context.WithCancel(context.Background())
	flowCtx := &FlowContext{
		DB:        q,
		FlowID:    reservedFlowID,
		Executor:  executor,
		Publisher: pub,
		MsgLog:    NewFlowMsgLogWorker(q, reservedFlowID, pub),
	}
	fw := &flowWorker{
		tc:      tc,
		wg:      &sync.WaitGroup{},
		ctx:     ctx,
		cancel:  cancel,
		taskMX:  &sync.Mutex{},
		taskST:  func() {},
		taskWG:  &sync.WaitGroup{},
		taskCCH: make(chan struct{}),
		input:   make(chan flowInput),
		flowCtx: flowCtx,
		logger:  logrus.WithField("flow_id", reservedFlowID),
	}
	fw.wg.Add(1)
	go fw.worker()
	t.Cleanup(func() {
		cancel()
		stopped := make(chan struct{})
		go func() {
			fw.wg.Wait()
			close(stopped)
		}()
		controllerReceive(t, stopped, "the flow worker to stop")
	})

	return fw, q
}

type report struct {
	message string
	result  string
	taskID  sql.NullInt64
}

func reports(q *createFakeQuerier) []report {
	var found []report
	for _, msg := range q.recordedMessages() {
		if msg.Type == database.MsglogTypeReport {
			found = append(found, report{message: msg.Message, taskID: msg.TaskID})
		}
	}
	for _, msg := range q.recordedResults() {
		if msg.Type == database.MsglogTypeReport {
			found = append(found, report{message: msg.Message, result: msg.Result, taskID: msg.TaskID})
		}
	}

	return found
}

type lifecycleFakeAssistant struct {
	AssistantWorker

	id int64
}

func (a *lifecycleFakeAssistant) GetAssistantID() int64 { return a.id }

func TestFlow_AddAssistant_RefusesAFinishedFlow(t *testing.T) {
	t.Parallel()

	fw := newFinishableWorker(
		&finishFakeQuerier{flow: database.Flow{ID: 42, Status: database.FlowStatusWaiting}},
		&callerFakeExecutor{},
	)
	require.NoError(t, fw.Finish(context.Background()))

	assert.ErrorIs(t, fw.AddAssistant(context.Background(), &lifecycleFakeAssistant{id: 5}), ErrFlowAlreadyStopped)
	assert.Empty(t, fw.ListAssistants(context.Background()),
		"nothing would ever finish an assistant added to a finished flow")
}

func TestFlow_Finish_LeavesTheFlowRecordedFinished(t *testing.T) {
	t.Parallel()

	sandboxErr := errors.New("docker is down")

	for _, tc := range []struct {
		name         string
		releaseErr   error
		openTask     bool
		wantStatuses []database.FlowStatus
	}{
		{
			name:         "a sandbox that cannot be released",
			releaseErr:   sandboxErr,
			wantStatuses: []database.FlowStatus{database.FlowStatusFinished},
		},
		{
			name:         "a last task that reports the flow waiting",
			openTask:     true,
			wantStatuses: []database.FlowStatus{database.FlowStatusWaiting, database.FlowStatusFinished},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			q := &finishFakeQuerier{flow: database.Flow{ID: 42, Status: database.FlowStatusRunning}}
			ex := &callerFakeExecutor{err: tc.releaseErr}
			fw := newFinishableWorker(q, ex)
			if tc.openTask {
				fw.tc = &scriptedTasks{tasks: []TaskWorker{&scriptedTask{updater: fw}}}
			}

			err := fw.Finish(context.Background())

			if tc.releaseErr != nil {
				assert.ErrorIs(t, err, tc.releaseErr, "the caller still learns the sandbox was left behind")
			} else {
				assert.NoError(t, err)
			}
			assert.True(t, ex.released)
			statuses := make([]database.FlowStatus, 0, len(q.flowStatus))
			for _, update := range q.flowStatus {
				statuses = append(statuses, update.Status)
			}
			assert.Equal(t, tc.wantStatuses, statuses,
				"a flow closed before its tasks would be reopened by their back propagation")
		})
	}
}

type lateInputFakeProvider struct {
	provider.Provider
}

func (p *lateInputFakeProvider) Name() provider.ProviderName { return provider.ProviderName("late") }
func (p *lateInputFakeProvider) Type() provider.ProviderType { return provider.ProviderOpenAI }

type lateInputFakeFlowProvider struct {
	providers.FlowProvider

	switches atomic.Int64
}

func (p *lateInputFakeFlowProvider) SetProvider(context.Context, provider.Provider) (bool, string, error) {
	p.switches.Add(1)

	return false, "", nil
}

func TestFlow_PutInput_RefusesInputAfterTheFlowFinished(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	flowProvider := &lateInputFakeFlowProvider{}
	flowCtx := &FlowContext{FlowID: 7, Provider: flowProvider}
	fw := &flowWorker{
		wg:      &sync.WaitGroup{},
		ctx:     ctx,
		cancel:  cancel,
		input:   make(chan flowInput),
		tc:      NewTaskController(flowCtx),
		flowCtx: flowCtx,
		logger:  logrus.WithField("flow_id", flowCtx.FlowID),
	}
	fw.wg.Add(1)
	go fw.worker()

	finished := make(chan error, 1)
	go func() { finished <- fw.finish() }()
	require.NoError(t, controllerReceive(t, finished, "finish to stop the worker"))

	for range 200 {
		require.NotPanics(t, func() {
			err := fw.PutInput(context.Background(), "late input", &lateInputFakeProvider{}, nil)
			assert.ErrorIs(t, err, context.Canceled)
		}, "an assistant's submit_flow_input can still hold the worker the user just finished")
	}
	assert.Zero(t, flowProvider.switches.Load(), "a finished flow does not have its provider switched by a late input")
}

func TestFlow_ReportFailure_TellsExactlyOneOfCallerAndMessageLog(t *testing.T) {
	notFound := errors.New("API returned unexpected status code: 404: The model `grok-4.7-latest` does not exist")
	onTask := sql.NullInt64{Int64: 11, Valid: true}

	for _, tc := range []struct {
		name       string
		tasks      *scriptedTasks
		input      string
		wantErr    string
		wantReport string
		wantTaskID sql.NullInt64
		wantResult string
		wantStatus database.FlowStatus
	}{
		{
			name:       "a task that cannot start after the input was taken",
			tasks:      &scriptedTasks{createErr: notFound, createGate: make(chan struct{})},
			input:      "scan 10.0.0.5",
			wantReport: "does not exist",
			wantResult: "scan 10.0.0.5",
			wantStatus: database.FlowStatusFailed,
		},
		{
			name:       "a task that fails while running",
			tasks:      &scriptedTasks{tasks: []TaskWorker{&scriptedTask{isWaiting: true, runErr: errors.New("agent chain: 404")}}},
			input:      "go on",
			wantReport: "404",
			wantTaskID: onTask,
			wantStatus: database.FlowStatusFailed,
		},
		{
			name:       "a task that cannot resume after loading",
			tasks:      &scriptedTasks{tasks: []TaskWorker{&scriptedTask{runErr: errors.New("provider is gone")}}},
			wantReport: "provider is gone",
			wantTaskID: onTask,
			wantStatus: database.FlowStatusFailed,
		},
		{
			name:       "a task creation the user stopped",
			tasks:      &scriptedTasks{createErr: context.Canceled},
			input:      "scan 10.0.0.5",
			wantStatus: database.FlowStatusWaiting,
		},
		{
			name: "an input the waiting task refuses",
			tasks: &scriptedTasks{tasks: []TaskWorker{
				&scriptedTask{isWaiting: true, inputErr: errors.New("subtask input rejected")},
			}},
			input:      "go on",
			wantErr:    "subtask input rejected",
			wantStatus: database.FlowStatusFailed,
		},
		{
			name:       "a task that cannot start at once",
			tasks:      &scriptedTasks{createErr: notFound, createDelay: 50 * time.Millisecond},
			input:      "scan 10.0.0.5",
			wantErr:    "does not exist",
			wantStatus: database.FlowStatusFailed,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fw, q := startScriptedFlowWorker(t, tc.tasks)

			if tc.input != "" {
				err := fw.PutInput(t.Context(), tc.input, nil, nil)
				if tc.wantErr == "" {
					require.NoError(t, err)
				} else {
					require.ErrorContains(t, err, tc.wantErr, "the caller shows this one itself")
				}
				if tc.tasks.createGate != nil {
					close(tc.tasks.createGate)
				}
			}

			require.Eventually(t, func() bool {
				statuses := q.recordedStatuses()
				return len(statuses) > 0 && statuses[len(statuses)-1] == tc.wantStatus
			}, 5*time.Second, 10*time.Millisecond, "the flow records the outcome of the input")

			if tc.wantReport == "" {
				assert.Never(t, func() bool { return len(reports(q)) > 0 }, 200*time.Millisecond, 10*time.Millisecond)

				return
			}
			require.Eventually(t, func() bool { return len(reports(q)) == 1 }, 5*time.Second, 10*time.Millisecond)
			found := reports(q)[0]
			assert.Contains(t, found.message, tc.wantReport)
			assert.Equal(t, tc.wantTaskID, found.taskID, "the report hangs on the task row when there is one")
			assert.Equal(t, tc.wantResult, found.result, "without a task row the input is kept for the user")
		})
	}
}

type preparedFlowExecutor struct {
	tools.FlowToolsExecutor

	prepared atomic.Bool
	calls    atomic.Int32
}

func (e *preparedFlowExecutor) Prepare(context.Context) error {
	e.calls.Add(1)
	e.prepared.Store(true)

	return nil
}

type sandboxOrderTask struct {
	TaskWorker

	executor         *preparedFlowExecutor
	done             chan struct{}
	ranBeforePrepare atomic.Bool
}

func (t *sandboxOrderTask) GetTaskID() int64  { return 5 }
func (t *sandboxOrderTask) GetTitle() string  { return "collect" }
func (t *sandboxOrderTask) IsCompleted() bool { return false }
func (t *sandboxOrderTask) IsWaiting() bool   { return false }
func (t *sandboxOrderTask) GetResult(context.Context) (string, error) {
	return "", nil
}
func (t *sandboxOrderTask) GetStatus(context.Context) (database.TaskStatus, error) {
	return database.TaskStatusFinished, nil
}
func (t *sandboxOrderTask) Run(context.Context) error {
	if !t.executor.prepared.Load() {
		t.ranBeforePrepare.Store(true)
	}
	close(t.done)

	return nil
}

func TestFlow_StartingWork_PreparesTheSandboxBeforeTheTaskRuns(t *testing.T) {
	executor := &preparedFlowExecutor{}
	task := &sandboxOrderTask{executor: executor, done: make(chan struct{})}
	fw, _ := startScriptedFlowWorkerWithExecutor(t, &scriptedTasks{createTask: task}, executor)

	require.NoError(t, fw.PutInput(t.Context(), "collect", nil, nil))
	controllerReceive(t, task.done, "the task to run")

	assert.False(t, task.ranBeforePrepare.Load(), "the task ran without its sandbox")
	assert.Positive(t, executor.calls.Load())
}

type loadFlowQuerier struct {
	database.Querier

	mx         sync.Mutex
	containers []database.Container
	tasks      []database.Task
	statuses   []database.UpdateContainerStatusParams
}

func (*loadFlowQuerier) EnsureFlowWallClockDeadline(
	ctx context.Context, _ database.EnsureFlowWallClockDeadlineParams,
) (sql.NullTime, error) {
	if err := ctx.Err(); err != nil {
		return sql.NullTime{}, err
	}

	return sql.NullTime{}, nil
}

func (*loadFlowQuerier) ClearFlowWallClockDeadline(ctx context.Context, _ int64) error {
	return ctx.Err()
}

func (q *loadFlowQuerier) GetUser(context.Context, int64) (database.GetUserRow, error) {
	return database.GetUserRow{ID: 7, Mail: "user@example.com", Name: "user"}, nil
}

func (q *loadFlowQuerier) GetUserPrompts(context.Context, int64) ([]database.Prompt, error) {
	return nil, nil
}

func (q *loadFlowQuerier) GetFlowPrimaryContainer(ctx context.Context, _ int64) (database.Container, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return database.Container{}, err
	}
	if len(q.containers) == 0 {
		return database.Container{}, errors.New("the flow has no primary container")
	}

	return q.containers[0], nil
}

func (q *loadFlowQuerier) GetFlowTasks(ctx context.Context, _ int64) ([]database.Task, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return append([]database.Task(nil), q.tasks...), nil
}

func (q *loadFlowQuerier) GetTaskSubtasks(ctx context.Context, taskID int64) ([]database.Subtask, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return []database.Subtask{{ID: taskID + 1000, TaskID: taskID, Status: database.SubtaskStatusFinished}}, nil
}

func (q *loadFlowQuerier) GetSubtaskPrimaryMsgChains(
	context.Context, sql.NullInt64,
) ([]database.Msgchain, error) {
	return []database.Msgchain{{ID: 1}}, nil
}

func (q *loadFlowQuerier) GetTaskPlannedSubtasks(context.Context, int64) ([]database.Subtask, error) {
	return nil, nil
}

func (q *loadFlowQuerier) GetFlowAssistants(context.Context, int64) ([]database.Assistant, error) {
	return nil, nil
}

func (q *loadFlowQuerier) GetFlowContainers(ctx context.Context, _ int64) ([]database.Container, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return append([]database.Container(nil), q.containers...), nil
}

func (q *loadFlowQuerier) UpdateContainerStatus(
	ctx context.Context, arg database.UpdateContainerStatusParams,
) (database.Container, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return database.Container{}, err
	}
	q.statuses = append(q.statuses, arg)
	for i := range q.containers {
		if q.containers[i].ID == arg.ID {
			q.containers[i].Status = arg.Status

			return q.containers[i], nil
		}
	}

	return database.Container{}, errors.New("no such container")
}

func (q *loadFlowQuerier) UpdateFlowStatus(
	ctx context.Context, arg database.UpdateFlowStatusParams,
) (database.Flow, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return database.Flow{}, err
	}

	return database.Flow{ID: arg.ID, Status: arg.Status}, nil
}

func (q *loadFlowQuerier) UpdateTaskStatus(
	ctx context.Context, arg database.UpdateTaskStatusParams,
) (database.Task, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return database.Task{}, err
	}

	return database.Task{ID: arg.ID, Status: arg.Status}, nil
}

func (q *loadFlowQuerier) UpdateTaskResult(
	ctx context.Context, arg database.UpdateTaskResultParams,
) (database.Task, error) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if err := ctx.Err(); err != nil {
		return database.Task{}, err
	}

	return database.Task{ID: arg.ID, Result: arg.Result}, nil
}

type loadFakeDocker struct {
	docker.DockerClient

	mx      sync.Mutex
	calls   int
	removed []string
}

func (d *loadFakeDocker) RunContainer(
	ctx context.Context,
	name string,
	containerType database.ContainerType,
	flowID int64,
	cfg *mobycontainer.Config,
	_ *mobycontainer.HostConfig,
) (database.Container, error) {
	if err := ctx.Err(); err != nil {
		return database.Container{}, err
	}
	d.mx.Lock()
	d.calls++
	d.mx.Unlock()

	return database.Container{
		ID:      8,
		FlowID:  flowID,
		Type:    containerType,
		Name:    name,
		Image:   cfg.Image,
		Status:  database.ContainerStatusRunning,
		LocalID: sql.NullString{String: "fresh", Valid: true},
	}, nil
}

func (d *loadFakeDocker) RemoveContainer(ctx context.Context, containerID string, _ int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mx.Lock()
	d.removed = append(d.removed, containerID)
	d.mx.Unlock()

	return nil
}

func (d *loadFakeDocker) IsContainerRunning(context.Context, string) (bool, error) {
	return true, nil
}

func (d *loadFakeDocker) callsMade() int {
	d.mx.Lock()
	defer d.mx.Unlock()

	return d.calls
}

type loadWorkerControllers struct {
	AgentLogController
	MsgLogController
	SearchLogController
	TermLogController
	VectorStoreLogController
	ToolCallLogController
	ScreenshotController
}

func (loadWorkerControllers) NewFlowAgentLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowAgentLogWorker, error) {
	return nil, nil
}

type loadFakeMsgLog struct {
	FlowMsgLogWorker
}

func (loadFakeMsgLog) PutTaskMsgResult(
	context.Context,
	database.MsglogType,
	int64,
	string, string, string,
	database.MsglogResultFormat,
) (int64, error) {
	return 1, nil
}

func (loadWorkerControllers) NewFlowMsgLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowMsgLogWorker, error) {
	return loadFakeMsgLog{}, nil
}
func (loadWorkerControllers) NewFlowSearchLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowSearchLogWorker, error) {
	return nil, nil
}
func (loadWorkerControllers) NewFlowTermLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowTermLogWorker, error) {
	return nil, nil
}
func (loadWorkerControllers) NewFlowVectorStoreLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowVectorStoreLogWorker, error) {
	return nil, nil
}
func (loadWorkerControllers) NewFlowToolCallLog(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowToolCallLogWorker, error) {
	return nil, nil
}
func (loadWorkerControllers) NewFlowScreenshot(
	context.Context, int64, subscriptions.FlowPublisher,
) (FlowScreenshotWorker, error) {
	return nil, nil
}

type loadFakeProviders struct {
	providers.ProviderController
}

func (p *loadFakeProviders) LoadFlowProvider(
	context.Context,
	provider.ProviderName,
	templates.Prompter,
	tools.FlowToolsExecutor,
	int64, int64,
	bool,
	string, string, string, string,
) (providers.FlowProvider, error) {
	return &loadFakeFlowProvider{}, nil
}

func (p *loadFakeProviders) GraphitiClient() *graphiti.Client { return nil }

type loadFakeFlowProvider struct {
	providers.FlowProvider
}

func (*loadFakeFlowProvider) Image() string                 { return "debian:latest" }
func (*loadFakeFlowProvider) Title() string                 { return "campaign" }
func (*loadFakeFlowProvider) Language() string              { return "English" }
func (*loadFakeFlowProvider) ToolCallIDTemplate() string    { return "" }
func (*loadFakeFlowProvider) Embedder() embeddings.Embedder { return unavailableEmbedder{} }
func (*loadFakeFlowProvider) SetAgentLogProvider(tools.AgentLogProvider) {
}
func (*loadFakeFlowProvider) SetMsgLogProvider(tools.MsgLogProvider) {}
func (*loadFakeFlowProvider) GetTaskResult(context.Context, int64) (*tools.TaskResult, error) {
	success := tools.Bool(true)

	return &tools.TaskResult{Success: &success, Result: "done"}, nil
}

func loadFlowWorkerForTest(
	t *testing.T,
	flow database.Flow,
	containers []database.Container,
	tasks []database.Task,
) (*flowWorker, *loadFlowQuerier, *loadFakeDocker, *cascadeFakePublisher) {
	t.Helper()

	q := &loadFlowQuerier{containers: containers, tasks: tasks}
	dkr := &loadFakeDocker{}
	pub := &cascadeFakePublisher{}
	fwc := flowWorkerCtx{
		db:     q,
		cfg:    &config.Config{DataDir: t.TempDir()},
		docker: dkr,
		provs:  &loadFakeProviders{},
		subs:   &cascadeFakeSubscriptions{pub: pub},
		flowProviderControllers: flowProviderControllers{
			alc:  loadWorkerControllers{},
			mlc:  loadWorkerControllers{},
			slc:  loadWorkerControllers{},
			tlc:  loadWorkerControllers{},
			vslc: loadWorkerControllers{},
			tclc: loadWorkerControllers{},
			sc:   loadWorkerControllers{},
		},
	}

	loaded, err := LoadFlowWorker(t.Context(), flow, fwc)
	require.NoError(t, err)
	fw := loaded.(*flowWorker)
	t.Cleanup(func() {
		fw.cancel()
		fw.wg.Wait()
	})

	return fw, q, dkr, pub
}

func TestFlow_LoadFlowWorker_CreatesSandboxOnlyForWorkThatContinues(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    database.FlowStatus
		tasks     []database.Task
		container database.ContainerStatus
		wantCalls int
	}{
		{
			name:      "a waiting flow with every task finished",
			status:    database.FlowStatusWaiting,
			tasks:     []database.Task{{ID: 11, FlowID: 42, Status: database.TaskStatusFinished}},
			container: database.ContainerStatusRunning,
		},
		{
			name:      "a waiting flow with a task to continue",
			status:    database.FlowStatusWaiting,
			tasks:     []database.Task{{ID: 12, FlowID: 42, Status: database.TaskStatusRunning}},
			container: database.ContainerStatusStopped,
			wantCalls: 1,
		},
		{
			name:      "a running flow",
			status:    database.FlowStatusRunning,
			container: database.ContainerStatusStopped,
			wantCalls: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := database.Flow{
				ID:                42,
				UserID:            7,
				Status:            tc.status,
				Title:             "campaign",
				Language:          "English",
				ModelProviderName: "custom",
				ModelProviderType: database.ProviderType("custom"),
				Functions:         []byte("{}"),
			}
			container := database.Container{
				ID:      1,
				FlowID:  42,
				Type:    database.ContainerTypePrimary,
				Name:    "crawlagi-terminal-42",
				Image:   "debian:latest",
				Status:  tc.container,
				LocalID: sql.NullString{String: "primary", Valid: true},
			}

			_, q, dkr, pub := loadFlowWorkerForTest(t, flow, []database.Container{container}, tc.tasks)

			assert.Equal(t, tc.wantCalls, dkr.callsMade(), "container creation at load")
			if tc.wantCalls == 0 {
				assert.Equal(t, []database.UpdateContainerStatusParams{{
					Status: database.ContainerStatusFailed,
					ID:     container.ID,
				}}, q.statuses, "an idle sandbox is not shown as connected")
				require.NotEmpty(t, pub.flowTerms)
				terms := pub.flowTerms[len(pub.flowTerms)-1]
				require.Len(t, terms, 1)
				assert.Equal(t, database.ContainerStatusFailed, terms[0].Status)
			}
		})
	}
}

// The write-up reaches the flow through the status its task writes.
func TestFlow_SetStatus_KeepsAFinishedFlowFinished(t *testing.T) {
	fw, q := startScriptedFlowWorker(t, &scriptedTasks{})

	require.NoError(t, fw.SetStatus(t.Context(), database.FlowStatusFinished))

	tw := &taskWorker{
		mx:      &sync.RWMutex{},
		updater: fw,
		taskCtx: &TaskContext{
			TaskID:      11,
			FlowContext: FlowContext{DB: q, FlowID: reservedFlowID, Publisher: &cascadeFakePublisher{}},
		},
	}
	require.NoError(t, tw.SetStatus(t.Context(), database.TaskStatusFinished))

	assert.Equal(t, []database.FlowStatus{database.FlowStatusFinished}, q.recordedStatuses(),
		"a finished flow reading waiting lists as open while every input to it is refused")
}

func TestFlow_Stop_EndsAWriteUpInFlight(t *testing.T) {
	obs.InitObserver(context.Background(), nil, nil, nil)

	task := &scriptedTask{isWaiting: true, started: make(chan struct{})}
	fw, _ := startScriptedFlowWorker(t, &scriptedTasks{tasks: []TaskWorker{task}})

	require.NoError(t, fw.Report(t.Context(), 0))
	controllerReceive(t, task.started, "the write-up to start")

	stopped := make(chan error, 1)
	go func() { stopped <- fw.Stop(context.Background()) }()

	select {
	case err := <-stopped:
		require.NoError(t, err)
	case <-time.After(15 * time.Second):
		t.Fatal("Stop waited out its task timeout on a write-up it cannot interrupt")
	}
	assert.ErrorIs(t, task.reportErr(), context.Canceled)
}

// A flow accepts input during a write-up, and that input starts a task of its own.
func TestFlow_RunReport_KeepsAWriteUpInFlightWhenInputArrives(t *testing.T) {
	obs.InitObserver(context.Background(), nil, nil, nil)

	task := &scriptedTask{isWaiting: true, started: make(chan struct{}), running: make(chan struct{})}
	fw, _ := startScriptedFlowWorker(t, &scriptedTasks{tasks: []TaskWorker{task}})

	require.NoError(t, fw.Report(t.Context(), 0))
	controllerReceive(t, task.started, "the write-up to start")

	require.NoError(t, fw.PutInput(t.Context(), "keep going", nil, nil))
	controllerReceive(t, task.running, "the input to reach the task")

	assert.Never(t, func() bool { return task.reportErr() != nil }, time.Second, 20*time.Millisecond,
		"the write-up cannot be re-derived once the flow is finished")
}

func TestFlow_RunReport_TellsTheMessageLogWhyAWriteUpFailed(t *testing.T) {
	obs.InitObserver(context.Background(), nil, nil, nil)

	for _, tc := range []struct {
		name       string
		answer     error
		budget     time.Duration
		wantReport string
	}{
		{name: "a write-up that outlives its allowance", budget: 50 * time.Millisecond, wantReport: "deadline exceeded"},
		{
			name:       "a write-up whose retry outlives its allowance",
			answer:     errors.New("chain: 529 overloaded"),
			budget:     200 * time.Millisecond,
			wantReport: "529 overloaded",
		},
		{name: "a write-up the task refuses as already done", answer: fmt.Errorf("%w: task 11", ErrTaskAlreadyCompleted)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := &scriptedTask{isWaiting: true, started: make(chan struct{}), answer: tc.answer}
			fw, q := startScriptedFlowWorker(t, &scriptedTasks{tasks: []TaskWorker{task}})

			require.NoError(t, fw.Report(t.Context(), tc.budget))
			controllerReceive(t, task.started, "the write-up to start")

			if tc.wantReport == "" {
				assert.Never(t, func() bool { return len(reports(q)) > 0 }, time.Second, 20*time.Millisecond,
					"the door answers a refusal to the caller, so it is no fault of the flow")

				return
			}
			require.Eventually(t, func() bool { return len(reports(q)) == 1 }, 10*time.Second, 10*time.Millisecond)
			assert.Contains(t, reports(q)[0].message, tc.wantReport)
			assert.Equal(t, int64(11), reports(q)[0].taskID.Int64, "the message belongs to the task it was asked about")
		})
	}
}

type completedTask struct {
	TaskWorker

	id   int64
	done bool
}

func (t *completedTask) GetTaskID() int64  { return t.id }
func (t *completedTask) IsCompleted() bool { return t.done }

func TestFlow_ReportableTask_PicksTheLastOpenTask(t *testing.T) {
	t.Parallel()

	open := func(id int64) TaskWorker { return &completedTask{id: id} }
	done := func(id int64) TaskWorker { return &completedTask{id: id, done: true} }

	for _, tc := range []struct {
		name  string
		tasks []TaskWorker
		want  int64
	}{
		{name: "the last of the open tasks", tasks: []TaskWorker{open(1), done(2), open(3), done(4)}, want: 3},
		{name: "no tasks at all"},
		{name: "only finished tasks", tasks: []TaskWorker{done(1), done(2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := reportableTask(tc.tasks)
			if tc.want == 0 {
				assert.Nil(t, got)

				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tc.want, got.GetTaskID(), "the one an operator means is the one they were just watching")
		})
	}
}

func TestFlow_ReportAllowance_FallsBackToTheDefaultWithoutABudget(t *testing.T) {
	t.Parallel()

	for budget, want := range map[time.Duration]time.Duration{
		0:                30 * time.Minute,
		-1:               30 * time.Minute,
		90 * time.Second: 90 * time.Second,
	} {
		assert.Equal(t, want, reportAllowance(budget), "budget %v", budget)
	}
}

func TestFlow_Report_RefusesAFlowWithNothingOpen(t *testing.T) {
	obs.InitObserver(context.Background(), nil, nil, nil)

	fw, _ := startScriptedFlowWorker(t, &scriptedTasks{})

	assert.ErrorIs(t, fw.Report(context.Background(), 0), ErrNothingToReport)
}

// sandboxFakeDocker ignores the context because the real sweep detaches from its caller itself.
type sandboxFakeDocker struct {
	docker.DockerClient

	mx      sync.Mutex
	killErr error
	killed  []string
	onSweep func()
}

func (d *sandboxFakeDocker) KillFlowCommands(_ context.Context, containerID string) error {
	d.mx.Lock()
	d.killed = append(d.killed, containerID)
	onSweep, killErr := d.onSweep, d.killErr
	d.mx.Unlock()

	if onSweep != nil {
		onSweep()
	}

	return killErr
}

func (d *sandboxFakeDocker) sweeps() []string {
	d.mx.Lock()
	defer d.mx.Unlock()

	return append([]string(nil), d.killed...)
}

func newStoppableWorker(dkr docker.DockerClient) *flowWorker {
	return &flowWorker{
		cfg:     &config.Config{},
		docker:  dkr,
		taskMX:  &sync.Mutex{},
		taskST:  func() {},
		taskWG:  &sync.WaitGroup{},
		flowCtx: &FlowContext{FlowID: 42},
		logger:  logrus.WithField("component", "test"),
	}
}

func TestFlow_Stop_EndsTheCommandsLeftRunningInTheSandbox(t *testing.T) {
	for _, tc := range []struct {
		name       string
		callerGone bool
		killErr    error
	}{
		{name: "with the caller waiting"},
		{name: "after the caller has gone", callerGone: true},
		{name: "when the sandbox cannot be swept", killErr: errors.New("docker is down")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dkr := &sandboxFakeDocker{killErr: tc.killErr}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.callerGone {
				cancel()
			}

			require.NoError(t, newStoppableWorker(dkr).Stop(ctx), "a sandbox that cannot be swept does not keep the flow running")
			assert.Equal(t, []string{"crawlagi-terminal-42", "crawlagi-terminal-42"}, dkr.sweeps(),
				"cancelling only detaches this side of a container exec: the command inside keeps running")
		})
	}
}

func TestFlow_Stop_SweepsTheSandboxAgainOnceItsTasksHaveStopped(t *testing.T) {
	dkr := &sandboxFakeDocker{}
	fw := newStoppableWorker(dkr)

	var (
		tasksStopped atomic.Bool
		afterTasks   []bool
		release      sync.Once
	)
	released := make(chan struct{})
	dkr.onSweep = func() {
		afterTasks = append(afterTasks, tasksStopped.Load())
		release.Do(func() { close(released) })
	}

	fw.taskWG.Add(1)
	go func() {
		<-released
		tasksStopped.Store(true)
		fw.taskWG.Done()
	}()

	require.NoError(t, fw.Stop(context.Background()))

	assert.Equal(t, []bool{false, true}, afterTasks,
		"a command the flow launched while it was stopping outlived the stop")
}

func TestFlow_PutInput_SaysWhetherTheInputWasAccepted(t *testing.T) {
	// A caller that cannot tell "never started" from "still running" either
	// duplicates the action by retrying or drops it by not retrying.
	newWorker := func(ctx context.Context, cancel context.CancelFunc) *flowWorker {
		flowCtx := &FlowContext{FlowID: 7, Provider: &lateInputFakeFlowProvider{}}

		return &flowWorker{
			wg:      &sync.WaitGroup{},
			ctx:     ctx,
			cancel:  cancel,
			input:   make(chan flowInput),
			tc:      NewTaskController(flowCtx),
			flowCtx: flowCtx,
			logger:  logrus.WithField("flow_id", flowCtx.FlowID),
		}
	}

	t.Run("nobody takes the input", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		fw := newWorker(ctx, cancel)

		callerCtx, callerCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer callerCancel()

		err := fw.PutInput(callerCtx, "scan the host", &lateInputFakeProvider{}, nil)
		assert.ErrorIs(t, err, ErrInputNotAccepted, "the worker never took it, so retrying is safe")
		assert.NotErrorIs(t, err, ErrInputAccepted)
	})

	t.Run("the worker takes it and the caller gives up first", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		fw := newWorker(ctx, cancel)

		taken := make(chan struct{})
		go func() {
			<-fw.input
			close(taken)
		}()

		callerCtx, callerCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer callerCancel()

		err := fw.PutInput(callerCtx, "scan the host", &lateInputFakeProvider{}, nil)
		controllerReceive(t, taken, "the worker to take the input")
		assert.ErrorIs(t, err, ErrInputAccepted, "the work is running, so retrying would duplicate it")
		assert.NotErrorIs(t, err, ErrInputNotAccepted)
	})

	t.Run("the worker takes it and is simply slower than flowInputTimeout", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		fw := newWorker(ctx, cancel)

		taken := make(chan struct{})
		go func() {
			<-fw.input
			close(taken)
		}()

		err := fw.PutInput(context.Background(), "scan the host", &lateInputFakeProvider{}, nil)
		controllerReceive(t, taken, "the worker to take the input")
		assert.NoError(t, err, "a slow worker is the ordinary case and has always been quiet")
	})
}
