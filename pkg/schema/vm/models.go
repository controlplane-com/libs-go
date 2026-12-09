/* hand-maintained — canonical source of truth (nodelibs/schema/src/vm.ts).
 * `joi:` tags drive pkg/validate.FromType; DSL on go-libs/schema/ipSet/models.go.
 *
 * Object-level relations/customs and the SecretLink / VmUser leaf rules all live in
 * vm/validate.go, via the Validator interface. */

package vm

// SecretLink is LocalLink+ToKind("secret") (its rule is in validate.go).
type SecretLink string

// VmUser is String().Max(32).Regex(vmUserRe) (its rule is in validate.go).
type VmUser string

// The following nominal leaf types are self-validating via the Validator interface;
// their ValidationRule methods (and the named regexes/customs) live in validate.go.

// VmImageLink is the strongly-typed replacement for the `imageLink` tag on
// VmSpecBootDiskSourceOci.Image (base ImageLink; the image kind check is embedded).
type VmImageLink string

// VmHttpUrl replaces `custom=vmHttpUrl` on VmSpecBootDiskSourceHttp.Url.
type VmHttpUrl string

// VmChecksum replaces `pattern=vmChecksum` on VmSpecBootDiskSourceHttp.Checksum.
type VmChecksum string

// VmVolumeSetUri replaces `pattern=vmVolumeSetUri` on VmSpecBootDiskPersist.VolumeSet.
type VmVolumeSetUri string

// VmNetName replaces `pattern=vmNetName` on VmSpecNetworks.Name.
type VmNetName string

// VmHost replaces `pattern=vmHost` on VmSpec.Hostname / VmSpec.Subdomain.
type VmHost string

// VmBase64 replaces `custom=vmBase64` on VmSpecCloudInit.UserDataBase64.
type VmBase64 string

type VmSpecBootDiskSourceOci struct {
	Image VmImageLink `json:"image"`
}

type VmSpecBootDiskSourceHttp struct {
	Url      VmHttpUrl  `json:"url"`
	Checksum VmChecksum `json:"checksum,omitzero"`
}

type VmSpecBootDiskSource struct {
	Oci  *VmSpecBootDiskSourceOci  `json:"oci,omitzero"`
	Http *VmSpecBootDiskSourceHttp `json:"http,omitzero"`
}

type VmSpecBootDiskPersist struct {
	VolumeSet VmVolumeSetUri `json:"volumeSet"`
}

type VmSpecBootDiskBus string

const (
	VmSpecBootDiskBusVirtio VmSpecBootDiskBus = "virtio"
	VmSpecBootDiskBusSata   VmSpecBootDiskBus = "sata"
	VmSpecBootDiskBusScsi   VmSpecBootDiskBus = "scsi"
)

func (VmSpecBootDiskBus) EnumValues() []string { return []string{"virtio", "sata", "scsi"} }

type VmSpecBootDisk struct {
	Source    *VmSpecBootDiskSource  `json:"source,omitzero"`
	Persist   *VmSpecBootDiskPersist `json:"persist,omitzero"`
	Bus       VmSpecBootDiskBus      `json:"bus,omitzero"`
	BootOrder *float64               `json:"bootOrder,omitzero"`
}

type VmSpecCpu struct {
	Sockets *float64 `json:"sockets,omitzero"`
	Threads *float64 `json:"threads,omitzero"`
}

type VmSpecFirmwareBootloader string

const (
	VmSpecFirmwareBootloaderBios VmSpecFirmwareBootloader = "bios"
	VmSpecFirmwareBootloaderEfi  VmSpecFirmwareBootloader = "efi"
)

func (VmSpecFirmwareBootloader) EnumValues() []string { return []string{"bios", "efi"} }

type VmSpecFirmwareSmbios struct {
	Manufacturer string `json:"manufacturer,omitzero"`
	Product      string `json:"product,omitzero"`
	Version      string `json:"version,omitzero"`
	Sku          string `json:"sku,omitzero"`
	Family       string `json:"family,omitzero"`
}

type VmSpecFirmware struct {
	Bootloader VmSpecFirmwareBootloader `json:"bootloader,omitzero"`
	SecureBoot *bool                    `json:"secureBoot,omitzero"`
	Uuid       string                   `json:"uuid,omitzero"`
	Serial     string                   `json:"serial,omitzero"`
	Smbios     *VmSpecFirmwareSmbios    `json:"smbios,omitzero"`
}

type VmSpecGuestOs string

const (
	VmSpecGuestOsLinux   VmSpecGuestOs = "linux"
	VmSpecGuestOsWindows VmSpecGuestOs = "windows"
)

func (VmSpecGuestOs) EnumValues() []string { return []string{"linux", "windows"} }

type VmSpecNetworks struct {
	Name VmNetName `json:"name,omitzero"`
}

type VmSpecCloudInit struct {
	UserData            string       `json:"userData,omitzero"`
	UserDataBase64      VmBase64     `json:"userDataBase64,omitzero"`
	UserDataSecret      SecretLink   `json:"userDataSecret,omitzero"`
	SshPublicKeySecrets []SecretLink `json:"sshPublicKeySecrets,omitzero"`
}

type VmSpecAccessCredentialsDeliveryMethod string

const (
	VmSpecAccessCredentialsDeliveryMethodQemuGuestAgent VmSpecAccessCredentialsDeliveryMethod = "qemuGuestAgent"
	VmSpecAccessCredentialsDeliveryMethodConfigDrive    VmSpecAccessCredentialsDeliveryMethod = "configDrive"
)

func (VmSpecAccessCredentialsDeliveryMethod) EnumValues() []string {
	return []string{"qemuGuestAgent", "configDrive"}
}

type VmSpecAccessCredentials struct {
	SshPublicKeySecret SecretLink                            `json:"sshPublicKeySecret"`
	Users              []VmUser                              `json:"users"`
	DeliveryMethod     VmSpecAccessCredentialsDeliveryMethod `json:"deliveryMethod,omitzero"`
}

type VmSpecRunStrategy string

const (
	VmSpecRunStrategyAlways         VmSpecRunStrategy = "Always"
	VmSpecRunStrategyRerunOnFailure VmSpecRunStrategy = "RerunOnFailure"
	VmSpecRunStrategyManual         VmSpecRunStrategy = "Manual"
	VmSpecRunStrategyHalted         VmSpecRunStrategy = "Halted"
)

func (VmSpecRunStrategy) EnumValues() []string {
	return []string{"Always", "RerunOnFailure", "Manual", "Halted"}
}

type VmSpecClock struct {
	Timezone string `json:"timezone,omitzero"`
}

type VmSpec struct {
	BootDisk          *VmSpecBootDisk           `json:"bootDisk,omitzero"`
	Cpu               *VmSpecCpu                `json:"cpu,omitzero"`
	Firmware          *VmSpecFirmware           `json:"firmware,omitzero"`
	GuestOS           VmSpecGuestOs             `json:"guestOS,omitzero"`
	Networks          []VmSpecNetworks          `json:"networks,omitzero"`
	CloudInit         *VmSpecCloudInit          `json:"cloudInit,omitzero"`
	AccessCredentials []VmSpecAccessCredentials `json:"accessCredentials,omitzero"`
	RunStrategy       VmSpecRunStrategy         `json:"runStrategy,omitzero"`
	Clock             *VmSpecClock              `json:"clock,omitzero"`
	Hostname          VmHost                    `json:"hostname,omitzero"`
	Subdomain         VmHost                    `json:"subdomain,omitzero"`
}
