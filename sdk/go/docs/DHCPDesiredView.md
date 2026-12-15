# DHCPDesiredView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Digest** | Pointer to **string** | Of the desired DHCP state. Set for a primary, and for a standby once its pair is ready; a standby without one keeps Kea stopped. | [optional] 
**HaCertSha256** | Pointer to **string** | Fingerprint of the HA certificate the control plane holds for this server. When it is not the agent&#39;s own, the agent uploads its certificate. | [optional] 
**PartnerRunning** | Pointer to **bool** | For a standby in a ready pair: whether its primary is running Kea, as the control plane last heard. A standby that cannot reach a running primary stops Kea. | [optional] 
**Role** | **string** | none is an instruction: this host serves no network, and a Kea that apiary configured here should stop. It is only ever sent after a lookup that succeeded. | 

## Methods

### NewDHCPDesiredView

`func NewDHCPDesiredView(role string, ) *DHCPDesiredView`

NewDHCPDesiredView instantiates a new DHCPDesiredView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPDesiredViewWithDefaults

`func NewDHCPDesiredViewWithDefaults() *DHCPDesiredView`

NewDHCPDesiredViewWithDefaults instantiates a new DHCPDesiredView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDigest

`func (o *DHCPDesiredView) GetDigest() string`

GetDigest returns the Digest field if non-nil, zero value otherwise.

### GetDigestOk

`func (o *DHCPDesiredView) GetDigestOk() (*string, bool)`

GetDigestOk returns a tuple with the Digest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigest

`func (o *DHCPDesiredView) SetDigest(v string)`

SetDigest sets Digest field to given value.

### HasDigest

`func (o *DHCPDesiredView) HasDigest() bool`

HasDigest returns a boolean if a field has been set.

### GetHaCertSha256

`func (o *DHCPDesiredView) GetHaCertSha256() string`

GetHaCertSha256 returns the HaCertSha256 field if non-nil, zero value otherwise.

### GetHaCertSha256Ok

`func (o *DHCPDesiredView) GetHaCertSha256Ok() (*string, bool)`

GetHaCertSha256Ok returns a tuple with the HaCertSha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHaCertSha256

`func (o *DHCPDesiredView) SetHaCertSha256(v string)`

SetHaCertSha256 sets HaCertSha256 field to given value.

### HasHaCertSha256

`func (o *DHCPDesiredView) HasHaCertSha256() bool`

HasHaCertSha256 returns a boolean if a field has been set.

### GetPartnerRunning

`func (o *DHCPDesiredView) GetPartnerRunning() bool`

GetPartnerRunning returns the PartnerRunning field if non-nil, zero value otherwise.

### GetPartnerRunningOk

`func (o *DHCPDesiredView) GetPartnerRunningOk() (*bool, bool)`

GetPartnerRunningOk returns a tuple with the PartnerRunning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerRunning

`func (o *DHCPDesiredView) SetPartnerRunning(v bool)`

SetPartnerRunning sets PartnerRunning field to given value.

### HasPartnerRunning

`func (o *DHCPDesiredView) HasPartnerRunning() bool`

HasPartnerRunning returns a boolean if a field has been set.

### GetRole

`func (o *DHCPDesiredView) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *DHCPDesiredView) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *DHCPDesiredView) SetRole(v string)`

SetRole sets Role field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


