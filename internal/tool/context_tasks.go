package tool

import "fmt"

// TaskAccess groups background-task handoff. A tool that wants to run its work
// out-of-band (currently only exec_cmd with background:true, plus the task_*
// management tools) reaches through here. The zero value has a nil Runner,
// meaning background mode is not available in this invocation — consumers
// nil-check Runner exactly as they did the old top-level ctx.TaskRunner.
type TaskAccess struct {
	Runner TaskRunner
}

// authorizeTaskAccess rejects stop/stdin from a different AI page than the one
// that started the task. Unbound tasks (TUI/CLI, empty owner) stay reachable.
// A caller with no client id cannot touch an owned task (blocks HTTP /exec
// without client_id from stopping another tab's background command).
func authorizeTaskAccess(runner TaskRunner, taskID, caller string) error {
	if runner == nil {
		return fmt.Errorf("background tasks unavailable in this invocation")
	}
	snap, _, _, ok := runner.GetSnapshot(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	if snap.SourceClientID != "" && caller != snap.SourceClientID {
		return fmt.Errorf("task %s belongs to another client", taskID)
	}
	return nil
}
