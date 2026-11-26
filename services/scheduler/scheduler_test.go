package scheduler

import "testing"

func TestCalculateCriticalPathAndLag(t *testing.T) {
	tasks := []Task{
		{ID: "design", Name: "Design", DurationDays: 3},
		{ID: "build", Name: "Build", DurationDays: 5, Predecessors: []Dependency{{TaskID: "design", Type: FinishToStart}}},
		{ID: "docs", Name: "Docs", DurationDays: 2, Predecessors: []Dependency{{TaskID: "design", Type: FinishToStart, Lag: 1}}},
		{ID: "launch", Name: "Launch", DurationDays: 1, Predecessors: []Dependency{{TaskID: "build", Type: FinishToStart}, {TaskID: "docs", Type: FinishToStart}}},
	}
	schedule, err := Calculate(tasks)
	if err != nil {
		t.Fatal(err)
	}
	if schedule.FinishDay != 9 {
		t.Fatalf("finish = %d, want 9", schedule.FinishDay)
	}
	if len(schedule.CriticalIDs) != 3 {
		t.Fatalf("critical path = %v", schedule.CriticalIDs)
	}
}

func TestCalculateRejectsCycle(t *testing.T) {
	_, err := Calculate([]Task{{ID: "a", Name: "A", Predecessors: []Dependency{{TaskID: "b", Type: FinishToStart}}}, {ID: "b", Name: "B", Predecessors: []Dependency{{TaskID: "a", Type: FinishToStart}}}})
	if err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestCalculateRejectsUnknownParent(t *testing.T) {
	_, err := Calculate([]Task{{ID: "child", ParentID: "missing", Name: "Child"}})
	if err == nil {
		t.Fatal("expected unknown parent error")
	}
}

func TestCalculateRejectsParentCycle(t *testing.T) {
	_, err := Calculate([]Task{{ID: "a", ParentID: "b", Name: "A"}, {ID: "b", ParentID: "a", Name: "B"}})
	if err == nil {
		t.Fatal("expected parent cycle error")
	}
}
