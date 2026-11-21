/* hand-maintained — canonical source of truth (nodelibs/schema/src/workloadOptions.ts).
 * `joi:` tags drive pkg/validate.FromType; DSL on go-libs/schema/ipSet/models.go.
 *
 * Object-level relations/customs wired in pkg/handlers (schema_reflect_workload.go):
 *   - OptionsAutoscaling      : Nand(metric,multi) Nand(target,multi) + Refine
 *       (parent-dependent ResourceTarget default(95); target<=100 when metric
 *        cpu/memory; target forbidden when metric keda; metricPercentile default)
 *   - OptionsAutoscalingMulti : Refine (multi[].target<=100 when metric cpu/memory)
 *   - OptionsAutoscalingKeda  : Refine (fallback requires a non-cpu/memory AverageValue trigger)
 *   - DefaultOptions          : Refine (spot deleteActiveField; capacityAI/cpu rules)
 *   - LocalOptionsItem        : Refine (same DefaultOptions rules)
 *
 * The type-driven optionsValidator (metric/timeout/scale-to-zero by workload type)
 * is applied by workload(A) at spec level (runOptionsValidator), NOT here. */

package workloadOptions

// LocationLink ports `LocalLink.custom(toKind('location'))`: a local link that must
// resolve to a resource of kind `location`. Replaces the `localLink=location` tag
// on LocalOptionsItem.Location.
type LocationLink string

type DefaultOptionsMultiZone struct {
	Enabled *bool `json:"enabled,omitzero"`
}

type DefaultOptions struct {
	Autoscaling             *OptionsAutoscaling      `json:"autoscaling,omitzero"`
	TimeoutSeconds          *float64                 `json:"timeoutSeconds,omitzero"`
	CapacityAI              *bool                    `json:"capacityAI,omitzero"`
	CapacityAIUpdateMinutes *float64                 `json:"capacityAIUpdateMinutes,omitzero"`
	Spot                    *bool                    `json:"spot,omitzero"`
	Debug                   *bool                    `json:"debug,omitzero"`
	Suspend                 *bool                    `json:"suspend,omitzero"`
	MultiZone               *DefaultOptionsMultiZone `json:"multiZone,omitzero"`
}

type KedaTriggerMetadata map[string]any

type KedaTriggerMetricType string

const (
	KedaTriggerMetricTypeAverageValue KedaTriggerMetricType = "AverageValue"
	KedaTriggerMetricTypeValue        KedaTriggerMetricType = "Value"
	KedaTriggerMetricTypeUtilization  KedaTriggerMetricType = "Utilization"
)

func (KedaTriggerMetricType) EnumValues() []string {
	return []string{"AverageValue", "Value", "Utilization"}
}

type KedaTriggerAuthenticationRef struct {
	Name string `json:"name"`
}

type KedaTrigger struct {
	Type              string                        `json:"type"`
	Metadata          KedaTriggerMetadata           `json:"metadata,omitzero"`
	Name              string                        `json:"name,omitzero"`
	UseCachedMetrics  *bool                         `json:"useCachedMetrics,omitzero"`
	MetricType        KedaTriggerMetricType         `json:"metricType,omitzero"`
	AuthenticationRef *KedaTriggerAuthenticationRef `json:"authenticationRef,omitzero"`
}

type LocalOptions []LocalOptionsItem

type LocalOptionsItemMultiZone struct {
	Enabled *bool `json:"enabled,omitzero"`
}

type LocalOptionsItem struct {
	Autoscaling             *OptionsAutoscaling        `json:"autoscaling,omitzero"`
	TimeoutSeconds          *float64                   `json:"timeoutSeconds,omitzero"`
	CapacityAI              *bool                      `json:"capacityAI,omitzero"`
	CapacityAIUpdateMinutes *float64                   `json:"capacityAIUpdateMinutes,omitzero"`
	Spot                    *bool                      `json:"spot,omitzero"`
	Debug                   *bool                      `json:"debug,omitzero"`
	Suspend                 *bool                      `json:"suspend,omitzero"`
	MultiZone               *LocalOptionsItemMultiZone `json:"multiZone,omitzero"`
	Location                LocationLink               `json:"location"`
}

type OptionsAutoscalingMetric string

const (
	OptionsAutoscalingMetricConcurrency OptionsAutoscalingMetric = "concurrency"
	OptionsAutoscalingMetricCpu         OptionsAutoscalingMetric = "cpu"
	OptionsAutoscalingMetricMemory      OptionsAutoscalingMetric = "memory"
	OptionsAutoscalingMetricRps         OptionsAutoscalingMetric = "rps"
	OptionsAutoscalingMetricLatency     OptionsAutoscalingMetric = "latency"
	OptionsAutoscalingMetricKeda        OptionsAutoscalingMetric = "keda"
	OptionsAutoscalingMetricDisabled    OptionsAutoscalingMetric = "disabled"
)

func (OptionsAutoscalingMetric) EnumValues() []string {
	return []string{"concurrency", "cpu", "memory", "rps", "latency", "keda", "disabled"}
}

type OptionsAutoscalingMulti struct {
	Metric any      `json:"metric,omitzero"`
	Target *float64 `json:"target,omitzero"`
}

type OptionsAutoscalingMetricPercentile string

const (
	OptionsAutoscalingMetricPercentileP50 OptionsAutoscalingMetricPercentile = "p50"
	OptionsAutoscalingMetricPercentileP75 OptionsAutoscalingMetricPercentile = "p75"
	OptionsAutoscalingMetricPercentileP99 OptionsAutoscalingMetricPercentile = "p99"
)

func (OptionsAutoscalingMetricPercentile) EnumValues() []string {
	return []string{"p50", "p75", "p99"}
}

type OptionsAutoscalingKedaAdvancedScalingModifiersMetricType string

const (
	OptionsAutoscalingKedaAdvancedScalingModifiersMetricTypeAverageValue OptionsAutoscalingKedaAdvancedScalingModifiersMetricType = "AverageValue"
	OptionsAutoscalingKedaAdvancedScalingModifiersMetricTypeValue        OptionsAutoscalingKedaAdvancedScalingModifiersMetricType = "Value"
	OptionsAutoscalingKedaAdvancedScalingModifiersMetricTypeUtilization  OptionsAutoscalingKedaAdvancedScalingModifiersMetricType = "Utilization"
)

func (OptionsAutoscalingKedaAdvancedScalingModifiersMetricType) EnumValues() []string {
	return []string{"AverageValue", "Value", "Utilization"}
}

type OptionsAutoscalingKedaAdvancedScalingModifiers struct {
	Target           string                                                   `json:"target,omitzero"`
	ActivationTarget string                                                   `json:"activationTarget,omitzero"`
	MetricType       OptionsAutoscalingKedaAdvancedScalingModifiersMetricType `json:"metricType,omitzero"`
	Formula          string                                                   `json:"formula,omitzero"`
}

// HpaScalingRules ports workloadOptions.ts HpaScalingRules (master fd601b5f6). Joi
// declares it once and uses it for both scaleUp and scaleDown, so it is one type here
// rather than the generator's two identical copies.
type HpaScalingRules struct {
	StabilizationWindowSeconds *float64               `json:"stabilizationWindowSeconds,omitzero"`
	SelectPolicy               HpaScalingSelectPolicy `json:"selectPolicy,omitzero"`
	Policies                   []HpaScalingPolicy     `json:"policies,omitzero"`
}

type HpaScalingSelectPolicy string

const (
	HpaScalingSelectPolicyMax      HpaScalingSelectPolicy = "Max"
	HpaScalingSelectPolicyMin      HpaScalingSelectPolicy = "Min"
	HpaScalingSelectPolicyDisabled HpaScalingSelectPolicy = "Disabled"
)

func (HpaScalingSelectPolicy) EnumValues() []string {
	return []string{"Max", "Min", "Disabled"}
}

type HpaScalingPolicy struct {
	Type          HpaScalingPolicyType `json:"type"`
	Value         float64              `json:"value"`
	PeriodSeconds float64              `json:"periodSeconds"`
}

type HpaScalingPolicyType string

const (
	HpaScalingPolicyTypePods    HpaScalingPolicyType = "Pods"
	HpaScalingPolicyTypePercent HpaScalingPolicyType = "Percent"
)

func (HpaScalingPolicyType) EnumValues() []string {
	return []string{"Pods", "Percent"}
}

type OptionsAutoscalingKedaAdvancedHorizontalPodAutoscalerConfigBehavior struct {
	ScaleUp   *HpaScalingRules `json:"scaleUp,omitzero"`
	ScaleDown *HpaScalingRules `json:"scaleDown,omitzero"`
}

type OptionsAutoscalingKedaAdvancedHorizontalPodAutoscalerConfig struct {
	Behavior *OptionsAutoscalingKedaAdvancedHorizontalPodAutoscalerConfigBehavior `json:"behavior,omitzero"`
}

type OptionsAutoscalingKedaAdvanced struct {
	ScalingModifiers              *OptionsAutoscalingKedaAdvancedScalingModifiers              `json:"scalingModifiers,omitzero"`
	HorizontalPodAutoscalerConfig *OptionsAutoscalingKedaAdvancedHorizontalPodAutoscalerConfig `json:"horizontalPodAutoscalerConfig,omitzero"`
}

type OptionsAutoscalingKedaFallbackBehavior string

const (
	OptionsAutoscalingKedaFallbackBehaviorStatic                  OptionsAutoscalingKedaFallbackBehavior = "static"
	OptionsAutoscalingKedaFallbackBehaviorCurrentReplicas         OptionsAutoscalingKedaFallbackBehavior = "currentReplicas"
	OptionsAutoscalingKedaFallbackBehaviorCurrentReplicasIfHigher OptionsAutoscalingKedaFallbackBehavior = "currentReplicasIfHigher"
	OptionsAutoscalingKedaFallbackBehaviorCurrentReplicasIfLower  OptionsAutoscalingKedaFallbackBehavior = "currentReplicasIfLower"
)

func (OptionsAutoscalingKedaFallbackBehavior) EnumValues() []string {
	return []string{"static", "currentReplicas", "currentReplicasIfHigher", "currentReplicasIfLower"}
}

type OptionsAutoscalingKedaFallback struct {
	FailureThreshold float64                                `json:"failureThreshold"`
	Replicas         float64                                `json:"replicas"`
	Behavior         OptionsAutoscalingKedaFallbackBehavior `json:"behavior,omitzero"`
}

type OptionsAutoscalingKeda struct {
	Triggers              []KedaTrigger                   `json:"triggers,omitzero"`
	Advanced              *OptionsAutoscalingKedaAdvanced `json:"advanced,omitzero"`
	Fallback              *OptionsAutoscalingKedaFallback `json:"fallback,omitzero"`
	PollingInterval       *float64                        `json:"pollingInterval,omitzero"`
	CooldownPeriod        *float64                        `json:"cooldownPeriod,omitzero"`
	InitialCooldownPeriod *float64                        `json:"initialCooldownPeriod,omitzero"`
}

type OptionsAutoscaling struct {
	Metric           OptionsAutoscalingMetric           `json:"metric,omitzero"`
	Multi            []OptionsAutoscalingMulti          `json:"multi,omitzero"`
	MetricPercentile OptionsAutoscalingMetricPercentile `json:"metricPercentile,omitzero"`
	// Target carries ResourceTarget's PARENT-AWARE default (validate.go) — 95
	// unless `multi` is set or the metric is keda (workloadOptions.ts:134-141) —
	// which no struct tag can express, so it is layered in OptionsAutoscaling's rule.
	Target           *float64                `json:"target,omitzero"`
	MaxScale         *float64                `json:"maxScale,omitzero"`
	MinScale         *float64                `json:"minScale,omitzero"`
	ScaleToZeroDelay *float64                `json:"scaleToZeroDelay,omitzero"`
	MaxConcurrency   *float64                `json:"maxConcurrency,omitzero"`
	Keda             *OptionsAutoscalingKeda `json:"keda,omitzero"`
}
