package machine

import (
	"context"
	"fmt"
	"time"

	"game/core/loader"

	"github.com/AllenDang/giu"
)

const (
	ResourcesLoadingStateIdentifier = "resources_loading"

	resourcesLoadTimeout = 30 * time.Second
)

type ResourcesLoadingState struct {
	loadJobsProvider loader.LoadJobsProvider
	data             ResourcesLoadingData
}

type ResourcesLoadingData struct {
	Batch  []loader.Job
	Worker loader.Worker
}

func NewResourcesLoadingState(loadJobsProvider loader.LoadJobsProvider) *ResourcesLoadingState {
	return &ResourcesLoadingState{
		loadJobsProvider: loadJobsProvider,
	}
}

func (s *ResourcesLoadingState) Identifier() StateIdentifier {
	return ResourcesLoadingStateIdentifier
}

func (s *ResourcesLoadingState) OnEnter(ctx context.Context) error {
	s.data = ResourcesLoadingData{
		Batch:  s.loadJobsProvider.Jobs(),
		Worker: loader.NewWorker(),
	}

	for _, job := range s.data.Batch {
		s.data.Worker.AppendJob(job)
	}

	if err := s.data.Worker.StartJobs(ctx, resourcesLoadTimeout); err != nil {
		return fmt.Errorf("starting jobs: %w", err)
	}

	return nil
}

func (s *ResourcesLoadingState) OnExit(_ context.Context) error {
	return nil
}

func (s *ResourcesLoadingState) Tick(ctx context.Context, _ Frame) (Event, error) {
	select {
	case <-s.data.Worker.Done():
	default:
		return NoEvent, nil
	}

	if err := s.data.Worker.CommitJobs(ctx); err != nil {
		return NoEvent, fmt.Errorf("committing resources: %w", err)
	}

	return ResourcesLoadedEvent, nil
}

func (s *ResourcesLoadingState) Draw(_ context.Context) error {
	return nil
}

func (s *ResourcesLoadingState) UI(_ context.Context, _ Frame) {
	finished, total := s.progress()
	ratio := fraction(finished, total)

	giu.SingleWindow().Layout(
		giu.Label("Loading resources"),
		giu.ProgressBar(ratio).Size(-1, 0).Overlayf("%d / %d", finished, total),
	)
}

func (s *ResourcesLoadingState) progress() (int, int) {
	finished := 0
	for _, job := range s.data.Batch {
		select {
		case <-job.Done():
			finished++
		default:
		}
	}

	return finished, len(s.data.Batch)
}

func fraction(finished, total int) float32 {
	if total == 0 {
		return 0
	}

	return float32(finished) / float32(total)
}
