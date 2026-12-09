/* auto-generated */

package base

import (
	"encoding/json"
	"reflect"
	"strings"
)

type ApiError struct {
	Status  *float64 `json:"status,omitzero"`
	Message string   `json:"message,omitzero"`
	Code    string   `json:"code,omitzero"`
	Details any      `json:"details,omitzero"`
	Id      string   `json:"id,omitzero"`
}

type BaseTags map[string]any

type Base struct {
	Id           string   `json:"id,omitzero"`
	Name         Name     `json:"name,omitzero"`
	Kind         Kind     `json:"kind,omitzero"`
	Version      *float64 `json:"version,omitzero"`
	Description  string   `json:"description,omitzero"`
	Tags         BaseTags `json:"tags,omitzero"`
	Created      string   `json:"created,omitzero"`
	LastModified string   `json:"lastModified,omitzero"`
	Links        Links    `json:"links,omitzero"`
}

type CloudProvider string

const (
	CloudProviderAws   CloudProvider = "aws"
	CloudProviderGcp   CloudProvider = "gcp"
	CloudProviderAzure CloudProvider = "azure"
	CloudProviderNgs   CloudProvider = "ngs"
)

type ImageLink string

type Kind string

const (
	KindOrg                  Kind = "org"
	KindCloudaccount         Kind = "cloudaccount"
	KindPolicy               Kind = "policy"
	KindUser                 Kind = "user"
	KindGroup                Kind = "group"
	KindResource             Kind = "resource"
	KindTask                 Kind = "task"
	KindPermissions          Kind = "permissions"
	KindServiceaccount       Kind = "serviceaccount"
	KindSecret               Kind = "secret"
	KindLocation             Kind = "location"
	KindGvc                  Kind = "gvc"
	KindWorkload             Kind = "workload"
	KindQuota                Kind = "quota"
	KindIdentity             Kind = "identity"
	KindDeployment           Kind = "deployment"
	KindEvent                Kind = "event"
	KindDomain               Kind = "domain"
	KindImage                Kind = "image"
	KindIpset                Kind = "ipset"
	KindResourcepolicy       Kind = "resourcepolicy"
	KindAgent                Kind = "agent"
	KindAccessreport         Kind = "accessreport"
	KindPolicymembership     Kind = "policymembership"
	KindDbcluster            Kind = "dbcluster"
	KindAuditctx             Kind = "auditctx"
	KindMemcachecluster      Kind = "memcachecluster"
	KindSpicedbcluster       Kind = "spicedbcluster"
	KindTenant               Kind = "tenant"
	KindMk8S                 Kind = "mk8s"
	KindCommand              Kind = "command"
	KindImagesummary         Kind = "imagesummary"
	KindVolumeset            Kind = "volumeset"
	KindSandboximage         Kind = "sandboximage"
	KindCertificategenerator Kind = "certificategenerator"
)

type Link struct {
	Rel  string `json:"rel"`
	Href string `json:"href"`
}

type Links []Link

type ListKind string

const (
	ListKindList ListKind = "list"
)

type ListItemKind string

const (
	ListItemKindOrg                  ListItemKind = "org"
	ListItemKindCloudaccount         ListItemKind = "cloudaccount"
	ListItemKindPolicy               ListItemKind = "policy"
	ListItemKindUser                 ListItemKind = "user"
	ListItemKindGroup                ListItemKind = "group"
	ListItemKindResource             ListItemKind = "resource"
	ListItemKindTask                 ListItemKind = "task"
	ListItemKindPermissions          ListItemKind = "permissions"
	ListItemKindServiceaccount       ListItemKind = "serviceaccount"
	ListItemKindSecret               ListItemKind = "secret"
	ListItemKindLocation             ListItemKind = "location"
	ListItemKindGvc                  ListItemKind = "gvc"
	ListItemKindWorkload             ListItemKind = "workload"
	ListItemKindQuota                ListItemKind = "quota"
	ListItemKindIdentity             ListItemKind = "identity"
	ListItemKindDeployment           ListItemKind = "deployment"
	ListItemKindEvent                ListItemKind = "event"
	ListItemKindAccount              ListItemKind = "account"
	ListItemKindDomain               ListItemKind = "domain"
	ListItemKindImage                ListItemKind = "image"
	ListItemKindIpset                ListItemKind = "ipset"
	ListItemKindResourcepolicy       ListItemKind = "resourcepolicy"
	ListItemKindAccessreport         ListItemKind = "accessreport"
	ListItemKindAgent                ListItemKind = "agent"
	ListItemKindAuditctx             ListItemKind = "auditctx"
	ListItemKindDbcluster            ListItemKind = "dbcluster"
	ListItemKindMemcachecluster      ListItemKind = "memcachecluster"
	ListItemKindSpicedbcluster       ListItemKind = "spicedbcluster"
	ListItemKindTenant               ListItemKind = "tenant"
	ListItemKindMk8S                 ListItemKind = "mk8s"
	ListItemKindCommand              ListItemKind = "command"
	ListItemKindPolicymembership     ListItemKind = "policymembership"
	ListItemKindPrimitive            ListItemKind = "primitive"
	ListItemKindForeign              ListItemKind = "foreign"
	ListItemKindLink                 ListItemKind = "link"
	ListItemKindImagesummary         ListItemKind = "imagesummary"
	ListItemKindVolumeset            ListItemKind = "volumeset"
	ListItemKindSandboximage         ListItemKind = "sandboximage"
	ListItemKindCertificategenerator ListItemKind = "certificategenerator"
)

type List struct {
	Kind     ListKind     `json:"kind,omitzero"`
	ItemKind ListItemKind `json:"itemKind,omitzero"`
	Items    []any        `json:"items"`
	Links    []Link       `json:"links"`
}

type LocalLink string

type MultiZoneOptions struct {
	Enabled *bool `json:"enabled,omitzero"`
}

type Name string

type Regex string

type Tags map[string]any

/* Some schema objects are declared `.unknown(true)`: they name a few properties and
 * accept any others, which round-trip untouched. A plain struct cannot hold those, so a
 * type that models one embeds Extras and delegates its JSON to the two helpers below —
 * otherwise decoding a stored value and re-encoding it silently deletes every property
 * the struct does not name. */

// Extras holds the unnamed properties of an `unknown(true)` object.
type Extras map[string]any

// ExtrasMarker tells the validate engine's decoder that allowed unknown keys of the
// enclosing struct belong here.
func (Extras) ExtrasMarker() {}

// namedKeys returns the json names the struct type itself declares.
func namedKeys(t reflect.Type) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		if name != "-" {
			out[name] = true
		}
	}
	return out
}

// MarshalExtras encodes v (which MUST be a defined-type alias of the real struct, so
// this does not recurse through its MarshalJSON) and splices the extras back in. A named
// property always wins over an extra of the same name.
func MarshalExtras(v any, extras Extras) ([]byte, error) {
	named, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if len(extras) == 0 {
		return named, nil
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(named, &merged); err != nil {
		return nil, err
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	for k, x := range extras {
		if _, taken := merged[k]; taken {
			continue
		}
		b, err := json.Marshal(x)
		if err != nil {
			return nil, err
		}
		merged[k] = b
	}
	return json.Marshal(merged)
}

// UnmarshalExtras decodes into v (a pointer to the alias) and collects every property the
// struct does not name into *extras.
func UnmarshalExtras(b []byte, v any, extras *Extras) error {
	if err := json.Unmarshal(b, v); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	known := namedKeys(reflect.TypeOf(v).Elem())
	*extras = nil
	for k, raw := range all {
		if known[k] {
			continue
		}
		var x any
		if err := json.Unmarshal(raw, &x); err != nil {
			return err
		}
		if *extras == nil {
			*extras = Extras{}
		}
		(*extras)[k] = x
	}
	return nil
}
