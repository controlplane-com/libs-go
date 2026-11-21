/* hand-maintained — canonical source of truth for the org logging providers.
 *
 * `validate:` struct tags drive pkg/validate.FromType. See
 * nodelibs/schema/src/orgLogging.ts and the tag DSL on
 * go-libs/schema/ipSet/models.go. The ElasticLogging .xor and the region-enum leaf
 * types (CloudWatchLoggingRegion, StackdriverLoggingLocation) are attached in
 * validate.go.
 */

package orgLogging

// CloudWatchLoggingRegion is orgLogging.ts:148 `Joi.string().valid(...AWS_REGIONS)`;
// EnumValues (below) carries the AWS_REGIONS list in TS declaration order.
type CloudWatchLoggingRegion string //ts:'us-east-1' | 'us-east-2' | 'us-west-1' | 'us-west-2' | 'ap-south-1' | 'ap-northeast-2' | 'ap-southeast-1' | 'ap-southeast-2' | 'ap-northeast-1' | 'eu-central-1' | 'eu-west-1' | 'eu-west-2' | 'eu-south-1' | 'eu-west-3' | 'eu-north-1' | 'me-south-1' | 'sa-east-1' | 'af-south-1'

type CloudWatchLoggingExtractFields map[string]string

type CloudWatchLogging struct {
	Region        CloudWatchLoggingRegion        `json:"region,omitzero"`
	Credentials   SecretLink                     `json:"credentials"`
	RetentionDays *float64                       `json:"retentionDays,omitzero"`
	GroupName     FluentBitTemplate              `json:"groupName"`
	StreamName    FluentBitTemplate              `json:"streamName"`
	ExtractFields CloudWatchLoggingExtractFields `json:"extractFields,omitzero"`
}

type CoralogixLoggingCluster string

type CoralogixLogging struct {
	Cluster     CoralogixLoggingCluster `json:"cluster,omitzero"`
	Credentials SecretLink              `json:"credentials"`
	App         LogPattern              `json:"app,omitzero"`
	Subsystem   LogPattern              `json:"subsystem,omitzero"`
}

type DatadogLoggingHost string

type DatadogLogging struct {
	Host        DatadogLoggingHost `json:"host,omitzero"`
	Credentials SecretLink         `json:"credentials"`
}

// ElasticLoggingAws ports orgLogging.ts AwsProvider.
type ElasticLoggingAws struct {
	Host        EsAmazonHost `json:"host"`
	Port        float64      `json:"port"`
	Index       string       `json:"index"`
	Type        string       `json:"type"`
	Credentials SecretLink   `json:"credentials"`
	Region      string       `json:"region"`
}

// ElasticLoggingElasticCloud ports orgLogging.ts ElastiCloudProvider.
type ElasticLoggingElasticCloud struct {
	Index       string     `json:"index"`
	Type        string     `json:"type"`
	Credentials SecretLink `json:"credentials"`
	CloudId     string     `json:"cloudId"`
}

// ElasticLoggingGeneric ports orgLogging.ts GenericESProvider.
type ElasticLoggingGeneric struct {
	Host        EsHost     `json:"host"`
	Port        *float64   `json:"port,omitzero"`
	Path        EsPath     `json:"path,omitzero"`
	Index       string     `json:"index"`
	Type        string     `json:"type"`
	Credentials SecretLink `json:"credentials"`
	Username    string     `json:"username,omitzero"`
	Password    string     `json:"password,omitzero"`
}

// ElasticLogging ports orgLogging.ts:224. .xor(elasticCloud, aws, generic) is
// attached by ValidationRule in validate.go.
type ElasticLogging struct {
	Aws          *ElasticLoggingAws          `json:"aws,omitzero"`
	ElasticCloud *ElasticLoggingElasticCloud `json:"elasticCloud,omitzero"`
	Generic      *ElasticLoggingGeneric      `json:"generic,omitzero"`
}

type FluentdLogging struct {
	Host string       `json:"host"`
	Port *FluentdPort `json:"port,omitzero"`
}

type LogzioLoggingListenerHost string

type LogzioLogging struct {
	ListenerHost LogzioLoggingListenerHost `json:"listenerHost,omitzero"`
	Credentials  SecretLink                `json:"credentials"`
}

type LokiLogging struct {
	Endpoint    string     `json:"endpoint"`
	Credentials SecretLink `json:"credentials,omitzero"`
	TenantId    string     `json:"tenantId,omitzero"`
}

type OpenTelemetryLoggingHeaders map[string]string

type OpenTelemetryLogging struct {
	Endpoint    string                      `json:"endpoint"`
	Headers     OpenTelemetryLoggingHeaders `json:"headers,omitzero"`
	Credentials SecretLink                  `json:"credentials,omitzero"`
}

type S3Logging struct {
	Bucket      string     `json:"bucket"`
	Region      string     `json:"region"`
	Prefix      string     `json:"prefix,omitzero"`
	Credentials SecretLink `json:"credentials"`
}

// StackdriverLoggingLocation is orgLogging.ts:232 `Joi.string().valid(...GCP_REGIONS)`;
// EnumValues (below) carries the GCP_REGIONS list in TS declaration order.
type StackdriverLoggingLocation string //ts:'us-east1' | 'us-east4' | 'us-central1' | 'us-west1' | 'europe-west4' | 'europe-west1' | 'europe-west3' | 'europe-west2' | 'asia-east1' | 'asia-southeast1' | 'asia-northeast1' | 'asia-south1' | 'australia-southeast1' | 'southamerica-east1' | 'africa-south1' | 'asia-east2' | 'asia-northeast2' | 'asia-northeast3' | 'asia-south2' | 'asia-southeast2' | 'australia-southeast2' | 'europe-central2' | 'europe-north1' | 'europe-southwest1' | 'europe-west10' | 'europe-west12' | 'europe-west6' | 'europe-west8' | 'europe-west9' | 'me-central1' | 'me-central2' | 'me-west1' | 'northamerica-northeast1' | 'northamerica-northeast2' | 'southamerica-west1' | 'us-east5' | 'us-south1' | 'us-west2' | 'us-west3' | 'us-west4'

type StackdriverLogging struct {
	Credentials SecretLink                 `json:"credentials"`
	Location    StackdriverLoggingLocation `json:"location,omitzero"`
}

type SyslogLoggingMode string

const (
	SyslogLoggingModeTcp SyslogLoggingMode = "tcp"
	SyslogLoggingModeUdp SyslogLoggingMode = "udp"
	SyslogLoggingModeTls SyslogLoggingMode = "tls"
)

type SyslogLoggingFormat string

const (
	SyslogLoggingFormatRfc3164 SyslogLoggingFormat = "rfc3164"
	SyslogLoggingFormatRfc5424 SyslogLoggingFormat = "rfc5424"
)

type SyslogLogging struct {
	Host     string              `json:"host"`
	Port     float64             `json:"port"`
	Mode     SyslogLoggingMode   `json:"mode,omitzero"`
	Format   SyslogLoggingFormat `json:"format,omitzero"`
	Severity float64             `json:"severity"`
}

// --- validation leaf types (ValidationRule methods live in validate.go) ---

// SecretLink is a localLink string pointing to a resource of kind secret. Fields
// keep their required/optional modifier tag.
type SecretLink string

// FluentBitTemplate is a fluent-bit template string: every $...$ pair must contain
// a '.' or ',' separator.
type FluentBitTemplate string

// LogPattern is a log pattern string: only {org}/{gvc}/{workload}/{location}
// template vars are allowed.
type LogPattern string

// EsHost is an RFC-1123-ish hostname (Joi.string().hostname()).
type EsHost string

// EsAmazonHost is a hostname that must additionally end with es.amazonaws.com
// (validHostname then esAmazonHost, in that order).
type EsAmazonHost string

// EsPath is an elasticsearch path that must start with '/'.
type EsPath string

// FluentdPort is the fluentd port. The field's min/max/integer/default modifier
// tags layer on top of the required-with-default custom.
type FluentdPort float64
