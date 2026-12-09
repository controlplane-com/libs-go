/* hand-maintained — canonical source of truth (nodelibs/schema/src/cronjob.ts).
 * `joi:` tags drive pkg/validate.FromType; DSL on go-libs/schema/ipSet/models.go.
 * Object customs (dynamic date defaults on JobExecutionCondition; delete-null
 * completionTime on JobExecutionStatus) are RegisterRefine'd in pkg/handlers. */

package cronjob

import "github.com/controlplane-com/libs-go/pkg/schema/containerstatus"

type JobExecutionCondition struct {
	Status             string `json:"status,omitzero"`
	Type               string `json:"type"`
	LastDetectionTime  string `json:"lastDetectionTime,omitzero"`
	LastTransitionTime string `json:"lastTransitionTime,omitzero"`
	Message            string `json:"message,omitzero"`
	Reason             string `json:"reason,omitzero"`
}

type JobExecutionStatusStatus string

const (
	JobExecutionStatusStatusSuccessful JobExecutionStatusStatus = "successful"
	JobExecutionStatusStatusFailed     JobExecutionStatusStatus = "failed"
	JobExecutionStatusStatusActive     JobExecutionStatusStatus = "active"
	JobExecutionStatusStatusPending    JobExecutionStatusStatus = "pending"
	JobExecutionStatusStatusInvalid    JobExecutionStatusStatus = "invalid"
	JobExecutionStatusStatusRemoved    JobExecutionStatusStatus = "removed"
	JobExecutionStatusStatusEmpty      JobExecutionStatusStatus = ""
)

// EnumValues resolves JobExecutionStatusStatus to Joi.string().valid(...) (incl. ”).
func (JobExecutionStatusStatus) EnumValues() []string {
	return []string{"successful", "failed", "active", "pending", "invalid", "removed", ""}
}

type JobExecutionStatusContainers map[string]containerstatus.ContainerStatus

type JobExecutionStatus struct {
	WorkloadVersion float64                      `json:"workloadVersion"`
	Status          JobExecutionStatusStatus     `json:"status,omitzero"`
	StartTime       string                       `json:"startTime,omitzero"`
	CompletionTime  string                       `json:"completionTime,omitzero"`
	Conditions      []JobExecutionCondition      `json:"conditions,omitzero"`
	Name            string                       `json:"name"`
	Replica         string                       `json:"replica,omitzero"`
	Containers      JobExecutionStatusContainers `json:"containers,omitzero"`
	Message         string                       `json:"message,omitzero"`
}
