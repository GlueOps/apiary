# IPAMNetworkSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Description** | Pointer to **string** |  | [optional] 
**Isolated** | Pointer to **bool** | Nobody else is on this segment. Without this, DHCP pools and network boot need the MAC filter. | [optional] 
**MacPrefix** | Pointer to **string** | The three octets guest MACs start with. DHCP addresses generate theirs from it. | [optional] 
**Name** | **string** |  | 

## Methods

### NewIPAMNetworkSettings

`func NewIPAMNetworkSettings(name string, ) *IPAMNetworkSettings`

NewIPAMNetworkSettings instantiates a new IPAMNetworkSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMNetworkSettingsWithDefaults

`func NewIPAMNetworkSettingsWithDefaults() *IPAMNetworkSettings`

NewIPAMNetworkSettingsWithDefaults instantiates a new IPAMNetworkSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMNetworkSettings) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMNetworkSettings) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMNetworkSettings) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMNetworkSettings) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDescription

`func (o *IPAMNetworkSettings) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IPAMNetworkSettings) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IPAMNetworkSettings) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IPAMNetworkSettings) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIsolated

`func (o *IPAMNetworkSettings) GetIsolated() bool`

GetIsolated returns the Isolated field if non-nil, zero value otherwise.

### GetIsolatedOk

`func (o *IPAMNetworkSettings) GetIsolatedOk() (*bool, bool)`

GetIsolatedOk returns a tuple with the Isolated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsolated

`func (o *IPAMNetworkSettings) SetIsolated(v bool)`

SetIsolated sets Isolated field to given value.

### HasIsolated

`func (o *IPAMNetworkSettings) HasIsolated() bool`

HasIsolated returns a boolean if a field has been set.

### GetMacPrefix

`func (o *IPAMNetworkSettings) GetMacPrefix() string`

GetMacPrefix returns the MacPrefix field if non-nil, zero value otherwise.

### GetMacPrefixOk

`func (o *IPAMNetworkSettings) GetMacPrefixOk() (*string, bool)`

GetMacPrefixOk returns a tuple with the MacPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacPrefix

`func (o *IPAMNetworkSettings) SetMacPrefix(v string)`

SetMacPrefix sets MacPrefix field to given value.

### HasMacPrefix

`func (o *IPAMNetworkSettings) HasMacPrefix() bool`

HasMacPrefix returns a boolean if a field has been set.

### GetName

`func (o *IPAMNetworkSettings) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IPAMNetworkSettings) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IPAMNetworkSettings) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


