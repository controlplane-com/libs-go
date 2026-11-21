/* hand-maintained — canonical source of truth (nodelibs/schema/src/deployment.ts).
 * `joi:` tags drive pkg/validate.FromType; DSL on go-libs/schema/ipSet/models.go.
 * Registered as the `deployment` kind via reflection in schema_reflect_workload.go. */

package deployment

import "github.com/controlplane-com/libs-go/pkg/schema/base"
import "github.com/controlplane-com/libs-go/pkg/schema/cronjob"
import "github.com/controlplane-com/libs-go/pkg/schema/containerstatus"

type Deployment struct {
	Name         base.Name         `json:"name"`
	Kind         base.Kind         `json:"kind,omitzero"`
	Links        base.Links        `json:"links,omitzero"`
	LastModified string            `json:"lastModified,omitzero"`
	Status       *DeploymentStatus `json:"status,omitzero"`
}

type DeploymentStatus struct {
	Endpoint                  string                       `json:"endpoint,omitzero"`
	Remote                    string                       `json:"remote,omitzero"`
	LastProcessedVersion      *float64                     `json:"lastProcessedVersion,omitzero"`
	ExpectedDeploymentVersion *float64                     `json:"expectedDeploymentVersion,omitzero"`
	Identity                  *DeploymentIdentity          `json:"identity,omitzero"`
	Internal                  any                          `json:"internal,omitzero"`
	Ready                     *bool                        `json:"ready,omitzero"`
	Deploying                 *bool                        `json:"deploying,omitzero"`
	Versions                  []DeploymentVersion          `json:"versions,omitzero"`
	JobExecutions             []cronjob.JobExecutionStatus `json:"jobExecutions,omitzero"`
	Message                   string                       `json:"message,omitzero"`
	DesiredScale              *float64                     `json:"desiredScale,omitzero"`
}

// DeploymentIdentity is the last identity version fully applied in this location
// (deployment.ts DeploymentIdentity, master 621e7da48).
type DeploymentIdentity struct {
	Link      string   `json:"link,omitzero"`
	Version   *float64 `json:"version,omitzero"`
	AppliedAt string   `json:"appliedAt,omitzero"`
}

type DeploymentVersionContainers map[string]containerstatus.ContainerStatus

type DeploymentVersion struct {
	Name         string                      `json:"name,omitzero"`
	Created      string                      `json:"created,omitzero"`
	Workload     *float64                    `json:"workload,omitzero"`
	Gvc          *float64                    `json:"gvc,omitzero"`
	Containers   DeploymentVersionContainers `json:"containers,omitzero"`
	Ready        *bool                       `json:"ready,omitzero"`
	Message      string                      `json:"message,omitzero"`
	Zone         string                      `json:"zone,omitzero"`
	DesiredScale *float64                    `json:"desiredScale,omitzero"`
}
