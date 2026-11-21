/* hand-maintained — canonical source of truth for the `volumeset` schema.
 * `validate:` tags + the type-attached Validator methods in validate.go drive
 * validation (replaces the schema_volumeset.go builder rule-trees). See
 * nodelibs/schema/src/volumeSet.ts.
 *
 * Leaf value types carry their own rule (validate.go):
 *   VsCpu/VsMemory → workload Cpu/Memory rules; SnapshotSchedule → ScheduleType
 *   rule + the snapshot-frequency custom; StatusWorkloadLink →
 *   LocalLink+toKind('workload'); PersistentVolumeStatusAttributes →
 *   pattern(String, String.allow('')). The storageClassSuffix / retentionDuration
 *   regexes are the StorageClassSuffix / SnapshotRetentionDuration nominal types.
 * Cross-field .custom()s (volumeSetSpecCustom, mountResourcesCustom,
 * volumeSetStatusDuplicateLocations, volumeSetTopCustom) are object-level
 * .Refine()s layered in each type's ValidationRule. */

package volumeSet

import "github.com/controlplane-com/libs-go/pkg/schema/base"

// --- leaf types ---

type VsCpu string              // → CpuRule()
type VsMemory string           // → MemoryRule()
type SnapshotSchedule string   // → scheduleTypeRule() + snapshotSchedule frequency custom
type StatusWorkloadLink string // → LocalLink.custom(toKind('workload'))

// StorageClassSuffix is the strongly-typed replacement for the
// `pattern=vsStorageClassSuffix` tag on VolumeSetSpec.StorageClassSuffix.
type StorageClassSuffix string

// SnapshotRetentionDuration is the strongly-typed replacement for the
// `pattern=vsSnapshotRetention` tag on SnapshotSpec.RetentionDuration.
type SnapshotRetentionDuration string

type CustomEncryptionRegion struct {
	KeyId string `json:"keyId,omitzero"`
}

type FileSystem struct {
	Name              string   `json:"name"`
	AccessMode        string   `json:"accessMode"`
	CommandsSupported []string `json:"commandsSupported,omitzero"`
}

type FileSystemType string

const (
	FileSystemTypeExt4   FileSystemType = "ext4"
	FileSystemTypeXfs    FileSystemType = "xfs"
	FileSystemTypeShared FileSystemType = "shared"
)

func (FileSystemType) EnumValues() []string { return []string{"ext4", "xfs", "shared"} }

type MountResources struct {
	MaxCpu    string `json:"maxCpu,omitzero"`
	MinCpu    string `json:"minCpu,omitzero"`
	MinMemory string `json:"minMemory,omitzero"`
	MaxMemory string `json:"maxMemory,omitzero"`
}

type PerformanceClassFeaturesSupported string

const (
	PerformanceClassFeaturesSupportedAutomaticExpansion PerformanceClassFeaturesSupported = "automatic-expansion"
	PerformanceClassFeaturesSupportedSnapshots          PerformanceClassFeaturesSupported = "snapshots"
)

type PerformanceClass struct {
	Name              string                              `json:"name"`
	MinCapacity       float64                             `json:"minCapacity"`
	MaxCapacity       float64                             `json:"maxCapacity"`
	FeaturesSupported []PerformanceClassFeaturesSupported `json:"featuresSupported,omitzero"`
}

type PerformanceClassName string

const (
	PerformanceClassNameGeneralPurposeSsd PerformanceClassName = "general-purpose-ssd"
	PerformanceClassNameHighThroughputSsd PerformanceClassName = "high-throughput-ssd"
	PerformanceClassNameShared            PerformanceClassName = "shared"
)

func (PerformanceClassName) EnumValues() []string {
	return []string{"general-purpose-ssd", "high-throughput-ssd", "shared"}
}

type PersistentVolumeStatusLifecycle string

const (
	PersistentVolumeStatusLifecycleCreating  PersistentVolumeStatusLifecycle = "creating"
	PersistentVolumeStatusLifecycleUnused    PersistentVolumeStatusLifecycle = "unused"
	PersistentVolumeStatusLifecycleUnbound   PersistentVolumeStatusLifecycle = "unbound"
	PersistentVolumeStatusLifecycleBound     PersistentVolumeStatusLifecycle = "bound"
	PersistentVolumeStatusLifecycleDeleted   PersistentVolumeStatusLifecycle = "deleted"
	PersistentVolumeStatusLifecycleRepairing PersistentVolumeStatusLifecycle = "repairing"
)

func (PersistentVolumeStatusLifecycle) EnumValues() []string {
	return []string{"creating", "unused", "unbound", "bound", "deleted", "repairing"}
}

// PersistentVolumeStatusAttributes → pattern(String, String().allow(”)) via
// RegisterType (the map value's allow(”) cannot be tagged).
type PersistentVolumeStatusAttributes map[string]string

// DiskType is volumeSet.ts's shared DiskTypes list (volumeSet.ts:238-244): one type for
// every field that spells `.valid(...DiskTypes)`, so a new disk type is added once.
type DiskType string

const (
	DiskTypeGp3                DiskType = "gp3"
	DiskTypePdBalanced         DiskType = "pd-balanced"
	DiskTypePdSsd              DiskType = "pd-ssd"
	DiskTypeHyperdiskBalanced  DiskType = "hyperdisk-balanced"
	DiskTypePremiumV2Lrs       DiskType = "PremiumV2_LRS"
	DiskTypeDoBlockStorage     DiskType = "do-block-storage"
	DiskTypeHcloudVolume       DiskType = "hcloud-volume"
	DiskTypeLinodeBlockStorage DiskType = "linode-block-storage"
	DiskTypeOciBvBalanced      DiskType = "oci-bv-balanced"
	DiskTypeHostpath           DiskType = "hostpath"
	DiskTypeJuicefs            DiskType = "juicefs"
)

func (DiskType) EnumValues() []string {
	return []string{"gp3", "pd-balanced", "pd-ssd", "hyperdisk-balanced", "PremiumV2_LRS",
		"do-block-storage", "hcloud-volume", "linode-block-storage", "oci-bv-balanced",
		"juicefs", "hostpath"}
}

// PersistentVolumeStatusDiskType names the field's type as the generator spelled it.
type PersistentVolumeStatusDiskType = DiskType

type PersistentVolumeStatus struct {
	Lifecycle           PersistentVolumeStatusLifecycle  `json:"lifecycle,omitzero"`
	StorageDeviceId     string                           `json:"storageDeviceId,omitzero"`
	OldStorageDeviceIds []string                         `json:"oldStorageDeviceIds,omitzero"`
	ResourceName        string                           `json:"resourceName,omitzero"`
	Index               float64                          `json:"index"`
	CurrentSize         float64                          `json:"currentSize"`
	CurrentBytesUsed    *float64                         `json:"currentBytesUsed,omitzero"`
	CurrentBytesFree    *float64                         `json:"currentBytesFree,omitzero"`
	Iops                *float64                         `json:"iops,omitzero"`
	Throughput          *float64                         `json:"throughput,omitzero"`
	Driver              string                           `json:"driver"`
	DiskType            PersistentVolumeStatusDiskType   `json:"diskType,omitzero"`
	VolumeSnapshots     []VolumeSnapshot                 `json:"volumeSnapshots,omitzero"`
	Attributes          PersistentVolumeStatusAttributes `json:"attributes,omitzero"`
	Zone                string                           `json:"zone,omitzero"`
	Node                string                           `json:"node,omitzero"`
}

type SnapshotSpec struct {
	CreateFinalSnapshot *bool                     `json:"createFinalSnapshot,omitzero"`
	RetentionDuration   SnapshotRetentionDuration `json:"retentionDuration,omitzero"`
	Schedule            SnapshotSchedule          `json:"schedule,omitzero"`
}

// VolumeSetTags aliases base.Tags for the reflection base-type registry.
type VolumeSetTags = base.Tags

type VolumeSet struct {
	Id           string           `json:"id,omitzero"`
	Name         base.Name        `json:"name,omitzero"`
	Kind         base.Kind        `json:"kind,omitzero"`
	Version      *float64         `json:"version,omitzero"`
	Description  string           `json:"description,omitzero"`
	Tags         VolumeSetTags    `json:"tags,omitzero"`
	Created      string           `json:"created,omitzero"`
	LastModified string           `json:"lastModified,omitzero"`
	Links        base.Links       `json:"links,omitzero"`
	Spec         VolumeSetSpec    `json:"spec"`
	Status       *VolumeSetStatus `json:"status,omitzero"`
	Gvc          any              `json:"gvc,omitzero"`
}

type VolumeSetConfigLocationVolumeZoneMap map[string]VolumeZoneMap

type VolumeSetConfig struct {
	LocationVolumeZoneMap VolumeSetConfigLocationVolumeZoneMap `json:"locationVolumeZoneMap,omitzero"`
}

type VolumeSetSpecCustomEncryptionRegions map[string]CustomEncryptionRegion

type VolumeSetSpecCustomEncryption struct {
	Regions VolumeSetSpecCustomEncryptionRegions `json:"regions,omitzero"`
}

type VolumeSetSpecAutoscalingPredictive struct {
	Enabled                *bool    `json:"enabled,omitzero"`
	LookbackHours          *float64 `json:"lookbackHours,omitzero"`
	ProjectionHours        *float64 `json:"projectionHours,omitzero"`
	MinDataPoints          *float64 `json:"minDataPoints,omitzero"`
	MinGrowthRateGBPerHour *float64 `json:"minGrowthRateGBPerHour,omitzero"`
	ScalingFactor          *float64 `json:"scalingFactor,omitzero"`
}

type VolumeSetSpecAutoscaling struct {
	MaxCapacity       *float64                            `json:"maxCapacity,omitzero"`
	MinFreePercentage *float64                            `json:"minFreePercentage,omitzero"`
	ScalingFactor     *float64                            `json:"scalingFactor,omitzero"`
	Predictive        *VolumeSetSpecAutoscalingPredictive `json:"predictive,omitzero"`
}

// VolumeSetSpecMountOptionsResources ports MountResources (volumeSet.ts:266); the
// cpu/memory ratio+range check is the mountResourcesCustom Refine.
type VolumeSetSpecMountOptionsResources struct {
	MaxCpu    VsCpu    `json:"maxCpu,omitzero"`
	MinCpu    VsCpu    `json:"minCpu,omitzero"`
	MinMemory VsMemory `json:"minMemory,omitzero"`
	MaxMemory VsMemory `json:"maxMemory,omitzero"`
}

type VolumeSetSpecMountOptions struct {
	Resources *VolumeSetSpecMountOptionsResources `json:"resources,omitzero"`
}

// VolumeSetSpec ports `VolumeSetSpec` (volumeSet.ts:318). Required + the
// volumeSetSpecCustom cross-field .custom() are the `required` tag on the parent
// field + the VolumeSetSpec Refine.
type VolumeSetSpec struct {
	InitialCapacity    float64                        `json:"initialCapacity"`
	PerformanceClass   PerformanceClassName           `json:"performanceClass,omitzero"`
	StorageClassSuffix StorageClassSuffix             `json:"storageClassSuffix,omitzero"`
	FileSystemType     FileSystemType                 `json:"fileSystemType,omitzero"`
	CustomEncryption   *VolumeSetSpecCustomEncryption `json:"customEncryption,omitzero"`
	Snapshots          *SnapshotSpec                  `json:"snapshots,omitzero"`
	Autoscaling        *VolumeSetSpecAutoscaling      `json:"autoscaling,omitzero"`
	MountOptions       *VolumeSetSpecMountOptions     `json:"mountOptions,omitzero"`
}

// VolumeSetStatus ports `VolumeSetStatus` (volumeSet.ts:166); the duplicate-location
// check is the volumeSetStatusDuplicateLocations Refine.
type VolumeSetStatus struct {
	ParentId       string                    `json:"parentId,omitzero"`
	UsedByWorkload StatusWorkloadLink        `json:"usedByWorkload,omitzero"`
	WorkloadLinks  []StatusWorkloadLink      `json:"workloadLinks,omitzero"`
	BindingId      string                    `json:"bindingId,omitzero"`
	Locations      []VolumeSetStatusLocation `json:"locations,omitzero"`
}

type VolumeSetStatusLocation struct {
	Name               string                   `json:"name"`
	Volumes            []PersistentVolumeStatus `json:"volumes,omitzero"`
	DesiredVolumeCount *float64                 `json:"desiredVolumeCount,omitzero"`
	ClusterId          string                   `json:"clusterId,omitzero"`
}

type VolumeSnapshotTags map[string]string

type VolumeSnapshot struct {
	Name    string               `json:"name"`
	Id      string               `json:"id,omitzero"`
	Created string               `json:"created"`
	Expires string               `json:"expires,omitzero"`
	Size    *float64             `json:"size,omitzero"`
	Tags    []VolumeSnapshotTags `json:"tags,omitzero"`
}

type VolumeZoneMap map[string]string
