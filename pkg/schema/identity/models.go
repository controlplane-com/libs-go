/* hand-maintained — canonical source of truth for the `identity` resource schema.
 * Was joi-to-go-generated from nodelibs/schema/src/identity.ts; now the canonical
 * definition. `validate:` struct tags carry the rules; pkg/validate.FromType reflects
 * over these types. Complex parts (xor/oxor, per-array Name/FQDN uniqueness, the gcp
 * scopes content-default) and the nominal leaf types (NetworkName/Ipv4Addr/
 * NetworkPort/NatsSubject and the pattern=/custom= tag replacements) carry their own
 * rules via the Validator interface in validate.go. See identity.ts for the Joi source.
 */

package identity

import "github.com/controlplane-com/libs-go/pkg/schema/base"

// --- named leaf types (element-level rules; see validate.go for their rules) ---

// AwsRoleName ports `AwsRoleName` (identity.ts:6).
type AwsRoleName string //ts:export

// PolicyRef ports `PolicyRef` (identity.ts:11).
type PolicyRef string //ts:export

// AwsInlinePolicy ports `AwsInlinePolicy`: the policy document as text, validated and compacted by the Joi schema.
type AwsInlinePolicy string //ts:export

// GcpRoleName ports `GcpRoleName` (identity.ts:15).
type GcpRoleName string //ts:export

// NetworkName ports `Joi.alternatives(Name, Joi.string().domain())` — a network
// resource name (a Name OR a domain).
type NetworkName string

// Ipv4Addr ports `Joi.string().ip({ version: 'ipv4' })` (optional CIDR).
type Ipv4Addr string

// NetworkPort ports `Joi.number().integer().min(0).max(65535)`.
type NetworkPort float64

// NatsSubject ports `Joi.string().trim().custom(validSubject)` — a valid NATS subject.
type NatsSubject string

// --- pattern=/custom= tag sites, now strongly-typed nominal types (rules in validate.go) ---

// GserviceAccount is the gcp service-account email (identity.ts:44) — the
// strongly-typed replacement for the `pattern=gserviceaccount` tag; the field keeps
// its trim/email tags.
type GserviceAccount string

// NgsTtl is the ngs response TTL (identity.ts:106) — replaces the `pattern=ngsTtl`
// tag.
type NgsTtl string

// GcpTargetService is a gcp serviceAttachment target (identity.ts:177) — replaces
// the `pattern=gcpServiceConnect,custom=gcpSvcConnTrim` tags; the leading/trailing
// slashes are trimmed after the pattern check. The field keeps its `required` tag.
type GcpTargetService string

// --- nominal link types (the `localLink=<kind>` tag sites; rules in validate.go) ---

// CloudAccountLink is an org-local link constrained to a "cloudaccount" — the
// aws/azure/gcp/ngs cloudAccountLink (identity.ts). The field keeps its `required`
// tag.
type CloudAccountLink string

// AgentLink is an org-local link constrained to an "agent" — networkResources[].
// agentLink (identity.ts).
type AgentLink string

// MemcacheClusterLink is an org-local link constrained to a "memcachecluster" —
// memcacheAccess[].clusterLink (identity.ts). The field keeps its `required` tag.
type MemcacheClusterLink string

// SpicedbClusterLink is an org-local link constrained to a "spicedbcluster" —
// spicedbAccess[].clusterLink (identity.ts). The field keeps its `required` tag.
type SpicedbClusterLink string

// --- collection nominal slice types (the `custom=dedupeEmpty` array sites; rules in validate.go) ---

// NatsSubjectList is `Joi.array().items(NatsSubject).custom(makeUnique())`.
type NatsSubjectList []NatsSubject

// Ipv4AddrList is `Joi.array().items(Ipv4Addr).custom(makeUnique())`; the field
// keeps its min/max tags.
type Ipv4AddrList []Ipv4Addr

// NetworkPortList is `Joi.array().items(NetworkPort).custom(makeUnique())`; the
// field keeps its min/max/sort/required tags.
type NetworkPortList []NetworkPort

// --- aws ---

type AwsIdentity struct {
	CloudAccountLink CloudAccountLink   `json:"cloudAccountLink"`
	PolicyRefs       []PolicyRef        `json:"policyRefs,omitzero"`
	InlinePolicy     AwsInlinePolicy    `json:"inlinePolicy,omitzero"`
	TrustPolicy      *AwsPolicyDocument `json:"trustPolicy,omitzero"`
	RoleName         AwsRoleName        `json:"roleName,omitzero"`
}

type AwsPolicyDocumentStatement map[string]any

// AwsPolicyDocument keeps the AWS-canonical capitalized keys `Version`/`Statement`
// (identity.ts:18) rather than the joi-to-go lowercased forms.
type AwsPolicyDocument struct {
	Version   string                       `json:"Version,omitzero"`
	Statement []AwsPolicyDocumentStatement `json:"Statement,omitzero"`
}

// --- azure ---

type AzureIdentity struct {
	CloudAccountLink CloudAccountLink      `json:"cloudAccountLink"`
	RoleAssignments  []AzureRoleAssignment `json:"roleAssignments,omitzero"`
}

type AzureRoleAssignment struct {
	Scope string   `json:"scope,omitzero"`
	Roles []string `json:"roles,omitzero"`
}

// --- gcp ---

// GcpConditionExpression is an IAM condition in CEL, naming only IAM attributes.
type GcpConditionExpression string

type GcpCondition struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description,omitzero"`
	Expression  GcpConditionExpression `json:"expression"`
}

type GcpIdentityBindings struct {
	Resource  string        `json:"resource,omitzero"`
	Roles     []GcpRoleName `json:"roles,omitzero"`
	Condition *GcpCondition `json:"condition,omitzero"`
}

type GcpIdentity struct {
	CloudAccountLink CloudAccountLink      `json:"cloudAccountLink"`
	Scopes           []string              `json:"scopes,omitzero"`
	ServiceAccount   GserviceAccount       `json:"serviceAccount,omitzero"`
	Bindings         []GcpIdentityBindings `json:"bindings,omitzero"`
}

// --- ngs ---

type NgsIdentityPub struct {
	Allow NatsSubjectList `json:"allow,omitzero"`
	Deny  NatsSubjectList `json:"deny,omitzero"`
}

type NgsIdentitySub struct {
	Allow NatsSubjectList `json:"allow,omitzero"`
	Deny  NatsSubjectList `json:"deny,omitzero"`
}

type NgsIdentityResp struct {
	Max *float64 `json:"max,omitzero"`
	Ttl NgsTtl   `json:"ttl,omitzero"`
}

type NgsIdentity struct {
	CloudAccountLink CloudAccountLink `json:"cloudAccountLink"`
	Pub              *NgsIdentityPub  `json:"pub,omitzero"`
	Sub              *NgsIdentitySub  `json:"sub,omitzero"`
	Resp             *NgsIdentityResp `json:"resp,omitzero"`
	Subs             *float64         `json:"subs,omitzero"`
	Data             *float64         `json:"data,omitzero"`
	Payload          *float64         `json:"payload,omitzero"`
}

// --- network resources ---

type NetworkResource struct {
	Name       NetworkName     `json:"name"`
	AgentLink  AgentLink       `json:"agentLink,omitzero"`
	IPs        Ipv4AddrList    `json:"IPs,omitzero"`
	FQDN       string          `json:"FQDN,omitzero"`
	ResolverIP Ipv4Addr        `json:"resolverIP,omitzero"`
	Ports      NetworkPortList `json:"ports"`
}

type NativeNetworkResourceAwsPrivateLink struct {
	EndpointServiceName string `json:"endpointServiceName"`
}

type NativeNetworkResourceGcpServiceConnect struct {
	TargetService GcpTargetService `json:"targetService"`
}

type NativeNetworkResource struct {
	Name              NetworkName                             `json:"name"`
	FQDN              string                                  `json:"FQDN,omitzero"`
	Ports             NetworkPortList                         `json:"ports"`
	AwsPrivateLink    *NativeNetworkResourceAwsPrivateLink    `json:"awsPrivateLink,omitzero"`
	GcpServiceConnect *NativeNetworkResourceGcpServiceConnect `json:"gcpServiceConnect,omitzero"`
}

// --- access ---

type MemcacheAccessRole string

const (
	MemcacheAccessRoleReadWrite MemcacheAccessRole = "readWrite"
)

func (MemcacheAccessRole) EnumValues() []string {
	return []string{string(MemcacheAccessRoleReadWrite)}
}

type MemcacheAccess struct {
	ClusterLink MemcacheClusterLink `json:"clusterLink"`
	Role        MemcacheAccessRole  `json:"role,omitzero"`
}

type SpicedbAccessRole string

const (
	SpicedbAccessRoleCheckPermission SpicedbAccessRole = "checkPermission"
	SpicedbAccessRoleRead            SpicedbAccessRole = "read"
	SpicedbAccessRoleWrite           SpicedbAccessRole = "write"
)

func (SpicedbAccessRole) EnumValues() []string {
	return []string{
		string(SpicedbAccessRoleCheckPermission),
		string(SpicedbAccessRoleRead),
		string(SpicedbAccessRoleWrite),
	}
}

type SpicedbAccess struct {
	ClusterLink SpicedbClusterLink `json:"clusterLink"`
	Role        SpicedbAccessRole  `json:"role,omitzero"`
}

// --- status (server-populated) ---

type StatusAws struct {
	LastError string `json:"lastError,omitzero"`
	Usable    *bool  `json:"usable,omitzero"`
}

type StatusGcp struct {
	LastError string `json:"lastError,omitzero"`
	Usable    *bool  `json:"usable,omitzero"`
}

type StatusAzure struct {
	LastError string `json:"lastError,omitzero"`
	Usable    *bool  `json:"usable,omitzero"`
}

type Status struct {
	ObjectName string       `json:"objectName,omitzero"`
	Aws        *StatusAws   `json:"aws,omitzero"`
	Gcp        *StatusGcp   `json:"gcp,omitzero"`
	Azure      *StatusAzure `json:"azure,omitzero"`
}

// --- top-level Identity (Base.keys) ---

// IdentityTags aliases base.Tags so the reflection base-type registry resolves it
// to the shared TagsRule.
type IdentityTags = base.Tags

type Identity struct {
	Id                     string                  `json:"id,omitzero"`
	Name                   base.Name               `json:"name,omitzero"`
	Kind                   base.Kind               `json:"kind,omitzero"`
	Version                *float64                `json:"version,omitzero"`
	Description            string                  `json:"description,omitzero"`
	Tags                   IdentityTags            `json:"tags,omitzero"`
	Created                string                  `json:"created,omitzero"`
	LastModified           string                  `json:"lastModified,omitzero"`
	Links                  base.Links              `json:"links,omitzero"`
	Aws                    *AwsIdentity            `json:"aws,omitzero"`
	Gcp                    *GcpIdentity            `json:"gcp,omitzero"`
	Azure                  *AzureIdentity          `json:"azure,omitzero"`
	Ngs                    *NgsIdentity            `json:"ngs,omitzero"`
	NetworkResources       []NetworkResource       `json:"networkResources,omitzero"`
	NativeNetworkResources []NativeNetworkResource `json:"nativeNetworkResources,omitzero"`
	MemcacheAccess         []MemcacheAccess        `json:"memcacheAccess,omitzero"`
	SpicedbAccess          []SpicedbAccess         `json:"spicedbAccess,omitzero"`
	Status                 *Status                 `json:"status,omitzero"`
	Gvc                    string                  `json:"gvc,omitzero"`
}
