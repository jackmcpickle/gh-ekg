package store

type Workflow struct {
	GithubID int64
	RepoID   int64
	Name     string
	Path     string
	State    string
}

type Run struct {
	GithubID   int64
	WorkflowID int64
	RepoID     int64
	RunNumber  int
	Event      string
	Status     string
	Conclusion string
	HeadBranch string
	HeadSHA    string
	Actor      string
	CreatedAt  string
	StartedAt  string
	UpdatedAt  string
	DurationMs int64
}

type Job struct {
	GithubID    int64
	RunID       int64
	Name        string
	Status      string
	Conclusion  string
	StartedAt   string
	CompletedAt string
	DurationMs  int64
}

type Step struct {
	ID          int64
	JobID       int64
	Number      int
	Name        string
	Status      string
	Conclusion  string
	StartedAt   string
	CompletedAt string
	DurationMs  int64
}

type TrendPoint struct {
	RunNumber  int
	DurationMs int64
	Conclusion string
}

type FailureInfo struct {
	RunID        int64
	RunNumber    int
	WorkflowName string
	JobName      string
	StepName     string
}

type CategoryHealth struct {
	Conclusion string
}

type BranchSummary struct {
	Branch         string
	LastConclusion string
	RunCount       int
}

type WorkflowStatus struct {
	WorkflowName string
	Conclusion   string
	FailingStep  string
}

type TerrainRun struct {
	Run
	WorkflowName string
	FailingStep  string
}
