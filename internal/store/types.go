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
