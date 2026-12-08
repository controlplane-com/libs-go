package cloudaccount

// validate.go attaches validation to the canonical cloudaccount types via the
// Validator interface — the go-libs home of what used to be
// pkg/handlers/schema_cloudaccount.go (the CloudAccount*Rule FromType shims) plus
// pkg/handlers/schema_reflect_cloudaccount.go (the RegisterPattern awsRoleArn /
// gcpProjectId, the base.CloudProvider mapping, and the cloudAccountRefine).
//
// cloudaccount.ts reflects from CloudAccount. The `data` field is a
// Joi.alternatives().conditional('provider', …); a field tag cannot carry a
// cross-field conditional, so Data stays `any` and the provider→credential-body
// selection is expressed by the object-level .Refine below (cloudAccountRefine),
// validating `data` against the selected config type and writing the normalized
// output (the expanded azure/ngs secretLink) back — exactly as the old registered
// schema did.
//
// The old `pattern=`/`localLink=` tags are replaced by strongly-typed field
// types: AwsRoleArn, GcpProjectId, and SecretLink (a LocalLink kind-checked to
// "secret").

import (
	"regexp"
	"strings"

	"github.com/controlplane-com/libs-go/pkg/schema/base"
	"github.com/controlplane-com/libs-go/pkg/schema/validate"
)

// ValidationRule reflects CloudAccount and layers the `data`
// alternatives().conditional('provider', …). This is the schema the
// "cloudaccount" kind validates against.
func (CloudAccount) ValidationRule() *validate.Rule {
	return validate.Reflect(CloudAccount{}).CustomTyped(cloudAccountRefine)
}

// cloudAccountRefine ports `data: Joi.alternatives().conditional('provider', [...])`
// (cloudaccount.ts):
// the provider scalar selects the credential body (gcp→GcpConfig, aws→AwsConfig,
// azure→AzureConfig, ngs→NgsConfig); an unmatched provider leaves `data`
// unconstrained (Joi's conditional with no matching branch and no otherwise). The
// selected shape is validated against `data`, and its normalized output (e.g. the
// expanded azure/ngs secretLink) is written back — matching the old builder.
func cloudAccountRefine(ca any, h *validate.Helper) (any, error) {
	var rule *validate.Rule
	switch validate.Str(ca, "provider") {
	case "gcp":
		rule = GcpConfig{}.ValidationRule()
	case "aws":
		rule = AwsConfig{}.ValidationRule()
	case "azure":
		rule = AzureConfig{}.ValidationRule()
	case "ngs":
		rule = NgsConfig{}.ValidationRule()
	default:
		return ca, nil // no matching branch → data unconstrained
	}

	data := validate.Get(ca, "data")
	if data == nil {
		if !dataPresent(ca, h) {
			return ca, nil
		}
		path := append(append([]string(nil), h.Path...), "data")
		err := &validate.Error{Type: "object.base", Message: `"data" must be of type object`, Path: path}
		return nil, h.WithCtx(err, "type", "object", "value", nil)
	}

	// ValidateAt, not Validate: validating from a fresh root reported an unknown key
	// inside `data` at path ["x"] with label "x" where TS says ["data","x"] / "data.x".
	out, verr := rule.ValidateAt(append(append([]string(nil), h.Path...), "data"), data, h.Ctx, validate.Prefs{})
	if verr != nil {
		return nil, verr
	}
	validate.Set(ca, "data", out)
	return ca, nil
}

// dataPresent tells a `data: null` body from one without data.
func dataPresent(ca any, h *validate.Helper) bool {
	if m, ok := ca.(map[string]any); ok {
		_, present := m["data"]
		return present
	}
	return h.Present("data")
}

// --- nested credential bodies (reflected; no object-level rules of their own) ---

// ValidationRule reflects AwsConfig (was CloudAccountAwsConfigRule / Joi AwsConfig).
func (AwsConfig) ValidationRule() *validate.Rule {
	return validate.Reflect(AwsConfig{}).CustomTyped(awsBoundaryRefine)
}

// awsBoundaryRefine ports AwsConfig's .custom: AWS takes a boundary only from the role's own
// partition and account, or an AWS managed one.
func awsBoundaryRefine(v any, h *validate.Helper) (any, error) {
	boundary := validate.Str(v, "boundaryPolicyArn")
	if boundary == "" {
		return v, nil
	}
	role, b := strings.Split(validate.Str(v, "roleArn"), ":"), strings.Split(boundary, ":")
	if len(role) < 5 || len(b) < 5 || b[1] != role[1] || (b[4] != role[4] && b[4] != "aws") {
		return nil, h.Errorf("any.custom", `"boundaryPolicyArn" must be in the partition and account of "roleArn", or AWS managed`)
	}
	return v, nil
}

// ValidationRule reflects GcpConfig (was CloudAccountGcpConfigRule / Joi GcpConfig).
func (GcpConfig) ValidationRule() *validate.Rule { return validate.Reflect(GcpConfig{}) }

// ValidationRule reflects AzureConfig (was CloudAccountAzureConfigRule / Joi AzureConfig).
func (AzureConfig) ValidationRule() *validate.Rule { return validate.Reflect(AzureConfig{}) }

// ValidationRule reflects NgsConfig (was CloudAccountNgsConfigRule / Joi NgsConfig).
func (NgsConfig) ValidationRule() *validate.Rule { return validate.Reflect(NgsConfig{}) }

// --- nominal leaf types (replace the old pattern=/localLink= tags) ---

// awsRoleArnRe ports AwsConfig.roleArn's regex (nodelibs/schema/src/cloudaccount.ts),
// formerly RegisterPattern("cloudAccountAwsRoleArn", …).
var awsRoleArnRe = regexp.MustCompile(`^arn:(aws|aws-us-gov|aws-cn):iam::[0-9]+:role/(.*/)?[^/]{1,64}$`)

func (AwsRoleArn) ValidationRule() *validate.Rule { return validate.String().Regex(awsRoleArnRe) }

var awsPolicyArnRe = regexp.MustCompile(`^arn:(aws|aws-us-gov|aws-cn):iam::([0-9]+|aws):policy/(.*/)?[^/]+$`)

func (AwsPolicyArn) ValidationRule() *validate.Rule { return validate.String().Regex(awsPolicyArnRe) }

// gcpProjectIDRe ports GcpConfig.projectId's regex (cloudaccount.ts); anchored, so it
// also fixes the length and bans the quotes and newlines the old one let through.
var gcpProjectIDRe = regexp.MustCompile(`^[a-z][-a-z0-9]{4,28}[a-z0-9]$`)

func (GcpProjectId) ValidationRule() *validate.Rule { return validate.String().Regex(gcpProjectIDRe) }

// gcpBridgeAccountEmailRe is GCP_BRIDGE_ACCOUNT_EMAIL (nodelibs/misc/src/gcpBridge.ts).
var gcpBridgeAccountEmailRe = regexp.MustCompile(`^cpln-[0-9][a-z0-9]{17}@[a-z][-a-z0-9]{4,28}[a-z0-9]\.iam\.gserviceaccount\.com$`)

func (GcpBridgeAccountEmail) ValidationRule() *validate.Rule {
	return validate.String().Regex(gcpBridgeAccountEmailRe)
}

// suffixRe is CloudAccountSuffix (cloudaccount.ts): 1-7 lowercase letters and digits.
var suffixRe = regexp.MustCompile(`^[a-z0-9]{1,7}$`)

func (Suffix) ValidationRule() *validate.Rule { return validate.String().Regex(suffixRe) }

func (SecretLink) ValidationRule() *validate.Rule {
	return base.LocalLinkRule().Custom(base.ToKind("secret"))
}
