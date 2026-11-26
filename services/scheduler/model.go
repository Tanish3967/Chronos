package scheduler

import "fmt"

type DependencyType string

const (
	FinishToStart  DependencyType = "FS"
	StartToStart   DependencyType = "SS"
	FinishToFinish DependencyType = "FF"
	StartToFinish  DependencyType = "SF"
)

type Dependency struct {
	TaskID string         `json:"taskId"`
	Type   DependencyType `json:"type"`
	Lag    int            `json:"lag"`
}

type Task struct {
	ID           string       `json:"id"`
	ParentID     string       `json:"parentId,omitempty"`
	Name         string       `json:"name"`
	DurationDays int          `json:"durationDays"`
	Progress     int          `json:"progress"`
	Predecessors []Dependency `json:"predecessors"`
}

type ScheduledTask struct {
	Task
	EarlyStart  int  `json:"earlyStart"`
	EarlyFinish int  `json:"earlyFinish"`
	LateStart   int  `json:"lateStart"`
	LateFinish  int  `json:"lateFinish"`
	Float       int  `json:"float"`
	Critical    bool `json:"critical"`
}

type Schedule struct {
	Tasks       []ScheduledTask `json:"tasks"`
	FinishDay   int             `json:"finishDay"`
	CriticalIDs []string        `json:"criticalIds"`
}

func (t Task) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("task id is required")
	}
	if t.Name == "" {
		return fmt.Errorf("task %q needs a name", t.ID)
	}
	if t.DurationDays < 0 {
		return fmt.Errorf("task %q has a negative duration", t.ID)
	}
	if t.Progress < 0 || t.Progress > 100 {
		return fmt.Errorf("task %q has invalid progress", t.ID)
	}
	return nil
}
