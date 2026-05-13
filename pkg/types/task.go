package types

// TaskStatus tracks execution progress of a single task.
type TaskStatus int

const (
	TaskPending TaskStatus = iota
	TaskReady
	TaskInProgress
	TaskCompleted
	TaskFailed
	TaskBlocked
)

func (s TaskStatus) String() string {
	switch s {
	case TaskPending:
		return "PENDING"
	case TaskReady:
		return "READY"
	case TaskInProgress:
		return "IN_PROGRESS"
	case TaskCompleted:
		return "COMPLETED"
	case TaskFailed:
		return "FAILED"
	case TaskBlocked:
		return "BLOCKED"
	default:
		return "UNKNOWN"
	}
}

// Task represents a single unit of work in the dependency-first DAG.
type Task struct {
	ID              string     `json:"id" yaml:"id"`
	Intent          string     `json:"intent" yaml:"intent"`
	Status          TaskStatus `json:"status" yaml:"status"`
	Dependencies    []string   `json:"dependencies" yaml:"dependencies"`
	CompletionCheck string     `json:"completion_check" yaml:"completion_check"`
	RiskLevel       string     `json:"risk_level" yaml:"risk_level"`
	Reversible      bool       `json:"reversible" yaml:"reversible"`
	SpecRef         string     `json:"spec_ref" yaml:"spec_ref"`
	ModuleArea      string     `json:"module_area" yaml:"module_area"`
}

// TaskDAG is a dependency-first directed acyclic graph of tasks.
type TaskDAG struct {
	Tasks     []Task   `json:"tasks" yaml:"tasks"`
	Edges     []Edge   `json:"edges" yaml:"edges"`
	TopoOrder []string `json:"topo_order" yaml:"topo_order"`
}

// Edge represents a dependency between two tasks.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"` // "blocks", "depends_on"
}
