/* hand-maintained — canonical source of truth for the `memcachecluster` schema.
 * `validate:` tags drive pkg/validate.FromType reflection (replaces the
 * schema_memcache.go builder). See nodelibs/schema/src/memcache.ts for the Joi
 * source and pkg/validate/reflect.go for the tag DSL. */

package memcache

import "github.com/controlplane-com/libs-go/pkg/schema/base"

// MemcacheLocationLink is the constrained element type for spec.locations —
// LocalLink.custom(toKind('location')) (registered → LocalLinkRule+ToKind).
type MemcacheLocationLink string

// MemcacheClusterTags aliases base.Tags so the reflection base-type registry
// resolves it to the shared TagsRule.
type MemcacheClusterTags = base.Tags

type ClusterSpecVersion string

const (
	ClusterSpecVersion1617 ClusterSpecVersion = "1.6.17"
	ClusterSpecVersion1522 ClusterSpecVersion = "1.5.22"
)

type ClusterSpecOptions struct {
	EvictionsDisabled  *bool    `json:"evictionsDisabled,omitzero"`
	IdleTimeoutSeconds *float64 `json:"idleTimeoutSeconds,omitzero"`
	MaxItemSizeKiB     *float64 `json:"maxItemSizeKiB,omitzero"`
	MaxConnections     *float64 `json:"maxConnections,omitzero"`
}

type ClusterSpec struct {
	NodeCount   float64                `json:"nodeCount"`
	NodeSizeGiB float64                `json:"nodeSizeGiB"`
	Version     ClusterSpecVersion     `json:"version,omitzero"`
	Options     *ClusterSpecOptions    `json:"options,omitzero"`
	Locations   []MemcacheLocationLink `json:"locations,omitzero"`
}

type ClusterStatus map[string]any

type MemcacheClusterSpecVersion string

const (
	MemcacheClusterSpecVersion1617 MemcacheClusterSpecVersion = "1.6.17"
	MemcacheClusterSpecVersion1522 MemcacheClusterSpecVersion = "1.5.22"
)

type MemcacheClusterSpecOptions struct {
	EvictionsDisabled  *bool    `json:"evictionsDisabled,omitzero"`
	IdleTimeoutSeconds *float64 `json:"idleTimeoutSeconds,omitzero"`
	MaxItemSizeKiB     *float64 `json:"maxItemSizeKiB,omitzero"`
	MaxConnections     *float64 `json:"maxConnections,omitzero"`
}

type MemcacheClusterSpec struct {
	NodeCount   float64                     `json:"nodeCount"`
	NodeSizeGiB float64                     `json:"nodeSizeGiB"`
	Version     MemcacheClusterSpecVersion  `json:"version,omitzero"`
	Options     *MemcacheClusterSpecOptions `json:"options,omitzero"`
	Locations   []MemcacheLocationLink      `json:"locations,omitzero"`
}

// MemcacheCluster ports `MemcacheCluster = Base.keys({spec: required, status})`.
type MemcacheCluster struct {
	Id           string              `json:"id,omitzero"`
	Name         base.Name           `json:"name,omitzero"`
	Kind         base.Kind           `json:"kind,omitzero"`
	Version      *float64            `json:"version,omitzero"`
	Description  string              `json:"description,omitzero"`
	Tags         MemcacheClusterTags `json:"tags,omitzero"`
	Created      string              `json:"created,omitzero"`
	LastModified string              `json:"lastModified,omitzero"`
	Links        base.Links          `json:"links,omitzero"`
	Spec         MemcacheClusterSpec `json:"spec"`
	Status       ClusterStatus       `json:"status,omitzero"`
}

type MemcacheOptions struct {
	EvictionsDisabled  *bool    `json:"evictionsDisabled,omitzero"`
	IdleTimeoutSeconds *float64 `json:"idleTimeoutSeconds,omitzero"`
	MaxItemSizeKiB     *float64 `json:"maxItemSizeKiB,omitzero"`
	MaxConnections     *float64 `json:"maxConnections,omitzero"`
}
