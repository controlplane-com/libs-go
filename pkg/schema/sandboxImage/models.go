/* hand-maintained — canonical source of truth for the `sandboximage` resource
 * schema. Ported from nodelibs/schema/src/sandboxImage.ts (master 48c49467c),
 * replacing the joi-to-go emission.
 *
 * `validate:` struct tags carry the rules validate.Reflect can express; the
 * ImageTag pattern, the two link types and the phase enum live in validate.go.
 * See go-libs/schema/ipSet/models.go for the tag DSL.
 */

package sandboxImage

import "github.com/controlplane-com/libs-go/pkg/schema/base"

// ImageTag ports `Joi.string().regex(/^[a-zA-Z0-9_][a-zA-Z0-9_\-.]*$/).max(128)` —
// the tag of the built image, an OCI tag without the leading separator classes.
type ImageTag string

// OrgImageLink ports `LocalLink.custom(toKind('image'))`: the org image the latest
// successful build produced.
type OrgImageLink string

// SandboxImageTags aliases base.Tags so the reflection base-type registry resolves
// it to the shared TagsRule.
type SandboxImageTags = base.Tags

// SandboxImageSpecBase carries the sole tenant-controlled build input. `base` is
// itself optional — omitting it supplements the standard sandbox base.
type SandboxImageSpecBase struct {
	Image base.ImageLink `json:"image,omitzero"`
}

type SandboxImageSpec struct {
	Base *SandboxImageSpecBase `json:"base,omitzero"`
	Tag  ImageTag              `json:"tag,omitzero"`
	Type SandboxImageSpecType  `json:"type,omitzero"`
}

// SandboxImageSpecType: dev builds the base plus the sandbox layer; session copies the base alone, for sessions.
type SandboxImageSpecType string

func (SandboxImageSpecType) EnumValues() []string { return []string{"dev", "session"} }

type SandboxImageStatusPhase string

const (
	SandboxImageStatusPhasePending  SandboxImageStatusPhase = "pending"
	SandboxImageStatusPhaseQueued   SandboxImageStatusPhase = "queued"
	SandboxImageStatusPhaseBuilding SandboxImageStatusPhase = "building"
	SandboxImageStatusPhaseReady    SandboxImageStatusPhase = "ready"
	SandboxImageStatusPhaseFailed   SandboxImageStatusPhase = "failed"
)

func (SandboxImageStatusPhase) EnumValues() []string {
	return []string{
		string(SandboxImageStatusPhasePending), string(SandboxImageStatusPhaseQueued),
		string(SandboxImageStatusPhaseBuilding), string(SandboxImageStatusPhaseReady),
		string(SandboxImageStatusPhaseFailed),
	}
}

type SandboxImageStatus struct {
	Phase            SandboxImageStatusPhase `json:"phase,omitzero"`
	ImageLink        OrgImageLink            `json:"imageLink,omitzero"`
	ImageRef         string                  `json:"imageRef,omitzero"`
	BuildId          string                  `json:"buildId,omitzero"`
	BuiltFingerprint string                  `json:"builtFingerprint,omitzero"`
	Error            string                  `json:"error,omitzero"`
	BuildDuration    *float64                `json:"buildDuration,omitzero"`
	LastBuildAt      string                  `json:"lastBuildAt,omitzero"`
}

type SandboxImage struct {
	Id           string              `json:"id,omitzero"`
	Name         base.Name           `json:"name,omitzero"`
	Kind         base.Kind           `json:"kind,omitzero"`
	Version      *float64            `json:"version,omitzero"`
	Description  string              `json:"description,omitzero"`
	Tags         SandboxImageTags    `json:"tags,omitzero"`
	Created      string              `json:"created,omitzero"`
	LastModified string              `json:"lastModified,omitzero"`
	Links        base.Links          `json:"links,omitzero"`
	Spec         SandboxImageSpec    `json:"spec"`
	Status       *SandboxImageStatus `json:"status,omitzero"`
}
