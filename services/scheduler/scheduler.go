package scheduler

import (
	"fmt"
	"sort"
)

type dates struct{ start, finish int }

// Calculate validates a dependency network, determines early/late dates, and marks its critical path.
// Dates are working-day offsets from the project start; calendar support is the next extension point.
func Calculate(tasks []Task) (Schedule, error) {
	byID := make(map[string]Task, len(tasks))
	for _, task := range tasks {
		if err := task.Validate(); err != nil {
			return Schedule{}, err
		}
		if _, exists := byID[task.ID]; exists {
			return Schedule{}, fmt.Errorf("duplicate task id %q", task.ID)
		}
		byID[task.ID] = task
	}
	for _, task := range tasks {
		for _, dep := range task.Predecessors {
			if _, ok := byID[dep.TaskID]; !ok {
				return Schedule{}, fmt.Errorf("task %q references unknown predecessor %q", task.ID, dep.TaskID)
			}
			switch dep.Type {
			case FinishToStart, StartToStart, FinishToFinish, StartToFinish:
			default:
				return Schedule{}, fmt.Errorf("task %q has invalid dependency type %q", task.ID, dep.Type)
			}
		}
		if task.ParentID != "" {
			if task.ParentID == task.ID {
				return Schedule{}, fmt.Errorf("task %q cannot be its own parent", task.ID)
			}
			if _, ok := byID[task.ParentID]; !ok {
				return Schedule{}, fmt.Errorf("task %q references unknown parent %q", task.ID, task.ParentID)
			}
		}
	}
	for _, task := range tasks {
		seen := map[string]bool{task.ID: true}
		parentID := task.ParentID
		for parentID != "" {
			if seen[parentID] {
				return Schedule{}, fmt.Errorf("task hierarchy contains a cycle involving %q", task.ID)
			}
			seen[parentID] = true
			parentID = byID[parentID].ParentID
		}
	}

	ordered, successors, err := topologicalOrder(tasks)
	if err != nil {
		return Schedule{}, err
	}
	forward := map[string]dates{}
	finish := 0
	for _, task := range ordered {
		start := 0
		for _, dep := range task.Predecessors {
			p := forward[dep.TaskID]
			switch dep.Type {
			case FinishToStart:
				start = max(start, p.finish+dep.Lag)
			case StartToStart:
				start = max(start, p.start+dep.Lag)
			case FinishToFinish:
				start = max(start, p.finish+dep.Lag-task.DurationDays)
			case StartToFinish:
				start = max(start, p.start+dep.Lag-task.DurationDays)
			}
		}
		forward[task.ID] = dates{start, start + task.DurationDays}
		finish = max(finish, start+task.DurationDays)
	}
	backward := map[string]dates{}
	for _, task := range tasks {
		backward[task.ID] = dates{finish - task.DurationDays, finish}
	}
	for i := len(ordered) - 1; i >= 0; i-- {
		task := ordered[i]
		latestStart, latestFinish := finish-task.DurationDays, finish
		for _, nextID := range successors[task.ID] {
			next, nextDates := byID[nextID], backward[nextID]
			for _, dep := range next.Predecessors {
				if dep.TaskID == task.ID {
					switch dep.Type {
					case FinishToStart:
						latestFinish = min(latestFinish, nextDates.start-dep.Lag)
					case StartToStart:
						latestStart = min(latestStart, nextDates.start-dep.Lag)
					case FinishToFinish:
						latestFinish = min(latestFinish, nextDates.finish-dep.Lag)
					case StartToFinish:
						latestStart = min(latestStart, nextDates.finish-dep.Lag)
					}
				}
			}
		}
		latestStart = min(latestStart, latestFinish-task.DurationDays)
		backward[task.ID] = dates{latestStart, latestStart + task.DurationDays}
	}

	result := Schedule{FinishDay: finish}
	for _, task := range tasks {
		early, late := forward[task.ID], backward[task.ID]
		item := ScheduledTask{Task: task, EarlyStart: early.start, EarlyFinish: early.finish, LateStart: late.start, LateFinish: late.finish, Float: late.start - early.start}
		item.Critical = item.Float == 0
		if item.Critical {
			result.CriticalIDs = append(result.CriticalIDs, item.ID)
		}
		result.Tasks = append(result.Tasks, item)
	}
	sort.Slice(result.Tasks, func(i, j int) bool { return result.Tasks[i].EarlyStart < result.Tasks[j].EarlyStart })
	return result, nil
}

func topologicalOrder(tasks []Task) ([]Task, map[string][]string, error) {
	indegree, byID, successors := map[string]int{}, map[string]Task{}, map[string][]string{}
	for _, t := range tasks {
		indegree[t.ID] = len(t.Predecessors)
		byID[t.ID] = t
	}
	for _, t := range tasks {
		for _, d := range t.Predecessors {
			successors[d.TaskID] = append(successors[d.TaskID], t.ID)
		}
	}
	ready, ordered := []string{}, []Task{}
	for _, t := range tasks {
		if indegree[t.ID] == 0 {
			ready = append(ready, t.ID)
		}
	}
	sort.Strings(ready)
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		ordered = append(ordered, byID[id])
		for _, next := range successors[id] {
			indegree[next]--
			if indegree[next] == 0 {
				ready = append(ready, next)
				sort.Strings(ready)
			}
		}
	}
	if len(ordered) != len(tasks) {
		return nil, nil, fmt.Errorf("dependencies contain a cycle")
	}
	return ordered, successors, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
