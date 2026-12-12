package bizstatus

type SiteBuildStatus string

const (
	SiteBuildPreparing        SiteBuildStatus = "preparing"
	SiteBuildSettling         SiteBuildStatus = "settling"
	SiteBuildCancelling       SiteBuildStatus = "cancelling"
	SiteBuildQueued           SiteBuildStatus = "queued"
	SiteBuildResolvingContext SiteBuildStatus = "resolving_context"
	SiteBuildPlanning         SiteBuildStatus = "planning"
	SiteBuildGeneratingSpec   SiteBuildStatus = "generating_spec"
	SiteBuildValidatingSpec   SiteBuildStatus = "validating_spec"
	SiteBuildRendering        SiteBuildStatus = "rendering"
	SiteBuildStoringArtifact  SiteBuildStatus = "storing_artifact"
	SiteBuildCompleted        SiteBuildStatus = "completed"
	SiteBuildFailed           SiteBuildStatus = "failed"
	SiteBuildCancelled        SiteBuildStatus = "cancelled"
)

func (s SiteBuildStatus) IsTerminal() bool {
	return s == SiteBuildCompleted || s == SiteBuildFailed || s == SiteBuildCancelled
}
