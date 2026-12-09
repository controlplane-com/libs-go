/* hand-maintained — canonical source of truth for the `serviceMap` schema.
 * ServiceMap is the materialized per-workload mTLS service-discovery map
 * (data-service/pkg/handlers/serviceMap.go); it is computed output returned
 * to the scheduler/actuator, never request-validated against an HTTP body.
 * The Joi rules are carried as struct tags anyway (every serviceMap.ts field is
 * `.required()`, and `type` is an enum) so that the day this shape IS validated —
 * or reused in a request schema — the constraints are already there rather than
 * silently absent.  on ServiceMap.LastUpdate additionally forces
 * the schema-ts generator to emit `Date` (mirrors gvc.Created / location.Created).
 */

package serviceMap

// ServicePortMap is a service-port to container-port mapping for a reachable
// workload (serviceMap.ts:3).
type ServicePortMap struct {
	ServicePort   float64 `json:"servicePort"`
	ContainerPort float64 `json:"containerPort"`
	Protocol      string  `json:"protocol,omitzero"`
}

// ServiceReplica is the per-location replica count for a replica-direct
// (stateful) workload (serviceMap.ts:9).
type ServiceReplica struct {
	Location string  `json:"location"`
	Replicas float64 `json:"replicas"`
}

// ServiceWorkloadType is Service.workload.type's enum (serviceMap.ts:19).
type ServiceWorkloadType string

const (
	ServiceWorkloadTypeServerless ServiceWorkloadType = "serverless"
	ServiceWorkloadTypeStandard   ServiceWorkloadType = "standard"
	ServiceWorkloadTypeCron       ServiceWorkloadType = "cron"
	ServiceWorkloadTypeStateful   ServiceWorkloadType = "stateful"
	ServiceWorkloadTypeVm         ServiceWorkloadType = "vm"
)

// EnumValues ports serviceMap.ts:19 `.valid('serverless','standard','cron','stateful','vm')`.
// Without it the constants were decoration and any string passed.
func (ServiceWorkloadType) EnumValues() []string {
	return []string{"serverless", "standard", "cron", "stateful", "vm"}
}

type ServiceWorkloadRouting string

const (
	ServiceWorkloadRoutingGvcEndpoint ServiceWorkloadRouting = "gvcEndpoint"
)

func (ServiceWorkloadRouting) EnumValues() []string { return []string{"gvcEndpoint"} }

// ServiceWorkload is the inline `workload` shape of Service (serviceMap.ts:15).
type ServiceWorkload struct {
	Name              string              `json:"name"`
	CanonicalEndpoint string              `json:"canonicalEndpoint"`
	PortMap           []ServicePortMap    `json:"portMap"`
	Type              ServiceWorkloadType `json:"type"`
	Replicas          []ServiceReplica    `json:"replicas,omitzero"`
	AgentAccessible   *bool               `json:"agentAccessible,omitzero"`
	// kata / scaleToZero landed on master while this port was branched
	// (serviceMap.ts:22-27): kata serverless has no knative queue-proxy, and
	// scale-to-zero ranks live pods above the standing activator entry.
	Kata        *bool                  `json:"kata,omitzero"`
	ScaleToZero *bool                  `json:"scaleToZero,omitzero"`
	Routing     ServiceWorkloadRouting `json:"routing,omitzero"`
}

// ServiceGvc is the inline `gvc` shape of Service (serviceMap.ts:23).
type ServiceGvc struct {
	Name  string `json:"name"`
	Alias string `json:"alias"`
}

// Service is a single reachable workload in a service map (serviceMap.ts:14).
type Service struct {
	Workload ServiceWorkload `json:"workload"`
	Gvc      ServiceGvc      `json:"gvc"`
}

// ServiceMap is the mTLS service-discovery map for a workload (serviceMap.ts:29).
type ServiceMap struct {
	Outbound      []Service `json:"outbound"`
	LastUpdate    string    `json:"lastUpdate"`
	OrgGvcAliases []string  `json:"orgGvcAliases,omitzero"`
}
