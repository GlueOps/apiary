# DHCPDesiredView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Digest** | Pointer to **string** | Of the desired DHCP state. Set only for a primary. | [optional] 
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


