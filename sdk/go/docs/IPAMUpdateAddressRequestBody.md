# IPAMUpdateAddressRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**AssignedTo** | Pointer to **string** |  | [optional] 
**InUse** | Pointer to **bool** | A VM has this DHCP address. | [optional] 
**Kind** | **string** |  | 
**Mac** | Pointer to **string** | Empty on a DHCP address generates one. | [optional] 

## Methods

### NewIPAMUpdateAddressRequestBody

`func NewIPAMUpdateAddressRequestBody(kind string, ) *IPAMUpdateAddressRequestBody`

NewIPAMUpdateAddressRequestBody instantiates a new IPAMUpdateAddressRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMUpdateAddressRequestBodyWithDefaults

`func NewIPAMUpdateAddressRequestBodyWithDefaults() *IPAMUpdateAddressRequestBody`

NewIPAMUpdateAddressRequestBodyWithDefaults instantiates a new IPAMUpdateAddressRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMUpdateAddressRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMUpdateAddressRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMUpdateAddressRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMUpdateAddressRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAssignedTo

`func (o *IPAMUpdateAddressRequestBody) GetAssignedTo() string`

GetAssignedTo returns the AssignedTo field if non-nil, zero value otherwise.

### GetAssignedToOk

`func (o *IPAMUpdateAddressRequestBody) GetAssignedToOk() (*string, bool)`

GetAssignedToOk returns a tuple with the AssignedTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignedTo

`func (o *IPAMUpdateAddressRequestBody) SetAssignedTo(v string)`

SetAssignedTo sets AssignedTo field to given value.

### HasAssignedTo

`func (o *IPAMUpdateAddressRequestBody) HasAssignedTo() bool`

HasAssignedTo returns a boolean if a field has been set.

### GetInUse

`func (o *IPAMUpdateAddressRequestBody) GetInUse() bool`

GetInUse returns the InUse field if non-nil, zero value otherwise.

### GetInUseOk

`func (o *IPAMUpdateAddressRequestBody) GetInUseOk() (*bool, bool)`

GetInUseOk returns a tuple with the InUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInUse

`func (o *IPAMUpdateAddressRequestBody) SetInUse(v bool)`

SetInUse sets InUse field to given value.

### HasInUse

`func (o *IPAMUpdateAddressRequestBody) HasInUse() bool`

HasInUse returns a boolean if a field has been set.

### GetKind

`func (o *IPAMUpdateAddressRequestBody) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *IPAMUpdateAddressRequestBody) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *IPAMUpdateAddressRequestBody) SetKind(v string)`

SetKind sets Kind field to given value.


### GetMac

`func (o *IPAMUpdateAddressRequestBody) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *IPAMUpdateAddressRequestBody) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *IPAMUpdateAddressRequestBody) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *IPAMUpdateAddressRequestBody) HasMac() bool`

HasMac returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


