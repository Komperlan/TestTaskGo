package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type stubRepository struct {
	createFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	getByIDFn func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	listFn    func(ctx context.Context) ([]taskdomain.Task, error)
}

func (s *stubRepository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if s.createFn == nil {
		panic("unexpected call to Create")
	}
	return s.createFn(ctx, task)
}

func (s *stubRepository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if s.getByIDFn == nil {
		panic("unexpected call to GetByID")
	}
	return s.getByIDFn(ctx, id)
}

func (s *stubRepository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if s.updateFn == nil {
		panic("unexpected call to Update")
	}
	return s.updateFn(ctx, task)
}

func (s *stubRepository) Delete(context.Context, int64) error {
	panic("unexpected call to Delete")
}

func (s *stubRepository) List(ctx context.Context) ([]taskdomain.Task, error) {
	if s.listFn == nil {
		panic("unexpected call to List")
	}
	return s.listFn(ctx)
}

func TestServiceCreateNormalizesRecurrence(t *testing.T) {
	repo := &stubRepository{
		createFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Recurrence.Type != taskdomain.RecurrenceSpecificDates {
				t.Fatalf("unexpected recurrence type: %q", task.Recurrence.Type)
			}

			wantDates := []string{"2026-04-07", "2026-04-21"}
			if len(task.Recurrence.Dates) != len(wantDates) {
				t.Fatalf("unexpected dates length: got %d want %d", len(task.Recurrence.Dates), len(wantDates))
			}
			for i := range wantDates {
				if task.Recurrence.Dates[i] != wantDates[i] {
					t.Fatalf("unexpected date at %d: got %s want %s", i, task.Recurrence.Dates[i], wantDates[i])
				}
			}

			return task, nil
		},
	}

	svc := NewService(repo)
	_, err := svc.Create(context.Background(), CreateInput{
		Title:       "Follow-up",
		Description: "Call patients",
		Status:      taskdomain.StatusNew,
		Recurrence: &taskdomain.Recurrence{
			Type:  taskdomain.RecurrenceSpecificDates,
			Dates: []string{"2026-04-21", "2026-04-07", "2026-04-21"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServiceCreateUsesDefaultRecurrenceWhenMissing(t *testing.T) {
	repo := &stubRepository{
		createFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Recurrence.Type != taskdomain.RecurrenceNone {
				t.Fatalf("unexpected recurrence type: got %q want %q", task.Recurrence.Type, taskdomain.RecurrenceNone)
			}
			return task, nil
		},
	}

	svc := NewService(repo)
	_, err := svc.Create(context.Background(), CreateInput{
		Title:       "One-time task",
		Description: "No recurrence in payload",
		Status:      taskdomain.StatusNew,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServiceListByDateFiltersByRecurrence(t *testing.T) {
	anchor := mustDate(t, "2026-04-01")

	repo := &stubRepository{
		listFn: func(context.Context) ([]taskdomain.Task, error) {
			return []taskdomain.Task{
				{
					ID:         1,
					Title:      "Always visible",
					Recurrence: taskdomain.Recurrence{Type: taskdomain.RecurrenceNone},
					CreatedAt:  anchor,
				},
				{
					ID:    2,
					Title: "Every 2 days",
					Recurrence: taskdomain.Recurrence{
						Type:       taskdomain.RecurrenceDailyEveryNDays,
						EveryNDays: 2,
					},
					CreatedAt: anchor,
				},
				{
					ID:    3,
					Title: "Monthly day 10",
					Recurrence: taskdomain.Recurrence{
						Type:      taskdomain.RecurrenceMonthlyDays,
						MonthDays: []int{10},
					},
					CreatedAt: anchor,
				},
			}, nil
		},
	}

	svc := NewService(repo)
	date := mustDate(t, "2026-04-03")

	tasks, err := svc.ListByDate(context.Background(), date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tasks) != 2 {
		t.Fatalf("unexpected tasks length: got %d want 2", len(tasks))
	}
	if tasks[0].ID != 1 || tasks[1].ID != 2 {
		t.Fatalf("unexpected task ids: got [%d %d] want [1 2]", tasks[0].ID, tasks[1].ID)
	}
}

func TestServiceListByDateDoesNotReturnTasksBeforeCreationDate(t *testing.T) {
	anchor := mustDate(t, "2026-04-10")

	repo := &stubRepository{
		listFn: func(context.Context) ([]taskdomain.Task, error) {
			return []taskdomain.Task{
				{
					ID:         1,
					Title:      "Future one-time task",
					Recurrence: taskdomain.Recurrence{Type: taskdomain.RecurrenceNone},
					CreatedAt:  anchor,
				},
			}, nil
		},
	}

	svc := NewService(repo)
	date := mustDate(t, "2026-04-09")

	tasks, err := svc.ListByDate(context.Background(), date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("unexpected tasks length: got %d want 0", len(tasks))
	}
}

func TestServiceUpdateKeepsExistingRecurrenceWhenFieldOmitted(t *testing.T) {
	repo := &stubRepository{
		getByIDFn: func(_ context.Context, id int64) (*taskdomain.Task, error) {
			if id != 42 {
				t.Fatalf("unexpected id: got %d want 42", id)
			}
			return &taskdomain.Task{
				ID:    42,
				Title: "Inventory",
				Recurrence: taskdomain.Recurrence{
					Type:      taskdomain.RecurrenceMonthDayParity,
					DayParity: taskdomain.DayParityEven,
				},
			}, nil
		},
		updateFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Recurrence.Type != taskdomain.RecurrenceMonthDayParity {
				t.Fatalf("unexpected recurrence type: got %q", task.Recurrence.Type)
			}
			if task.Recurrence.DayParity != taskdomain.DayParityEven {
				t.Fatalf("unexpected day parity: got %q", task.Recurrence.DayParity)
			}
			return task, nil
		},
	}

	svc := NewService(repo)
	_, err := svc.Update(context.Background(), 42, UpdateInput{
		Title:       "Inventory updated",
		Description: "Inventory updated description",
		Status:      taskdomain.StatusInProgress,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func mustDate(t *testing.T, rawDate string) time.Time {
	t.Helper()

	date, err := time.Parse(time.DateOnly, rawDate)
	if err != nil {
		t.Fatalf("parse date %q: %v", rawDate, err)
	}

	return date
}
