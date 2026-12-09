/* hand-maintained — canonical source of truth for the `serviceaccount` resource.
 * Was joi-to-go-generated from nodelibs/schema/src/serviceaccount.ts; `validate:`
 * tags carry the rules. See serviceaccount.ts for the Joi source.
 */

package serviceaccount

import "github.com/controlplane-com/libs-go/pkg/schema/base"

// ServiceAccountTags aliases base.Tags for the reflection base-type registry.
type ServiceAccountTags = base.Tags

type ServiceAccountOrigin string

const (
	ServiceAccountOriginDefault ServiceAccountOrigin = "default"
	ServiceAccountOriginBuiltin ServiceAccountOrigin = "builtin"
)

func (ServiceAccountOrigin) EnumValues() []string {
	return []string{string(ServiceAccountOriginDefault), string(ServiceAccountOriginBuiltin)}
}

type ServiceAccount struct {
	Id           string               `json:"id,omitzero"`
	Name         base.Name            `json:"name,omitzero"`
	Kind         base.Kind            `json:"kind,omitzero"`
	Version      *float64             `json:"version,omitzero"`
	Description  string               `json:"description,omitzero"`
	Tags         ServiceAccountTags   `json:"tags,omitzero"`
	Created      string               `json:"created,omitzero"`
	LastModified string               `json:"lastModified,omitzero"`
	Links        base.Links           `json:"links,omitzero"`
	Keys         []ServiceAccountKey  `json:"keys,omitzero"`
	Origin       ServiceAccountOrigin `json:"origin,omitzero"`
}

type ServiceAccountKey struct {
	Name        string `json:"name,omitzero"`
	Created     string `json:"created,omitzero"`
	Key         string `json:"key,omitzero"`
	Description string `json:"description"`
}
