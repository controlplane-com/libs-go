/* auto-generated */

package crmevent

type CrmEventPayloadOrgCreated struct {
	Version   float64 `json:"version"`
	Name      string  `json:"name,omitzero"`
	AccountId string  `json:"accountId,omitzero"`
}

type CrmEventPayloadOrgUserCreated struct {
	Version   float64 `json:"version"`
	Org       string  `json:"org,omitzero"`
	AccountId string  `json:"accountId,omitzero"`
	Email     string  `json:"email,omitzero"`
}

type CrmEventPayloadOrgUserRemoved struct {
	Version   float64 `json:"version"`
	Org       string  `json:"org,omitzero"`
	AccountId string  `json:"accountId,omitzero"`
	Email     string  `json:"email,omitzero"`
}

type CrmEventPayloadAccountCreated struct {
	Version float64 `json:"version"`
	Name    string  `json:"name,omitzero"`
	Id      string  `json:"id,omitzero"`
}

type CrmEventPayloadAccountUserCreated struct {
	Version   float64 `json:"version"`
	AccountId string  `json:"accountId,omitzero"`
	Email     string  `json:"email,omitzero"`
}

type CrmEventPayloadAccountUserRemoved struct {
	Version   float64 `json:"version"`
	AccountId string  `json:"accountId,omitzero"`
	Email     string  `json:"email,omitzero"`
}

type CrmEventPayload struct {
	OrgCreated         *CrmEventPayloadOrgCreated         `json:"orgCreated,omitzero"`
	OrgUserCreated     *CrmEventPayloadOrgUserCreated     `json:"orgUserCreated,omitzero"`
	OrgUserRemoved     *CrmEventPayloadOrgUserRemoved     `json:"orgUserRemoved,omitzero"`
	AccountCreated     *CrmEventPayloadAccountCreated     `json:"accountCreated,omitzero"`
	AccountUserCreated *CrmEventPayloadAccountUserCreated `json:"accountUserCreated,omitzero"`
	AccountUserRemoved *CrmEventPayloadAccountUserRemoved `json:"accountUserRemoved,omitzero"`
}

type CrmEvent struct {
	Id        string           `json:"id,omitzero"`
	Created   string           `json:"created,omitzero"`
	Delivered string           `json:"delivered,omitzero"`
	Payload   *CrmEventPayload `json:"payload,omitzero"`
}
