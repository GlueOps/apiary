# IPAMAddAddressesRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**AssignedTo** | Pointer to **string** |  | [optional] 
**First** | **string** |  | 
**Kind** | **string** |  | 
**Last** | Pointer to **string** | The end of a range; empty adds one address. | [optional] 
**Mac** | Pointer to **string** | Only for a single address. A DHCP address without one has it generated from the network&#39;s prefix. | [optional] 

## Methods

### NewIPAMAddAddressesRequestBody

`func NewIPAMAddAddressesRequestBody(first string, kind string, ) *IPAMAddAddressesRequestBody`

NewIPAMAddAddressesRequestBody instantiates a new IPAMAddAddressesRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMAddAddressesRequestBodyWithDefaults

`func NewIPAMAddAddressesRequestBodyWithDefaults() *IPAMAddAddressesRequestBody`

NewIPAMAddAddressesRequestBodyWithDefaults instantiates a new IPAMAddAddressesRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMAddAddressesRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMAddAddressesRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMAddAddressesRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMAddAddressesRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAssignedTo

`func (o *IPAMAddAddressesRequestBody) GetAssignedTo() string`

GetAssignedTo returns the AssignedTo field if non-nil, zero value otherwise.

### GetAssignedToOk

`func (o *IPAMAddAddressesRequestBody) GetAssignedToOk() (*string, bool)`

GetAssignedToOk returns a tuple with the AssignedTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignedTo

`func (o *IPAMAddAddressesRequestBody) SetAssignedTo(v string)`

SetAssignedTo sets AssignedTo field to given value.

### HasAssignedTo

`func (o *IPAMAddAddressesRequestBody) HasAssignedTo() bool`

HasAssignedTo returns a boolean if a field has been set.

### GetFirst

`func (o *IPAMAddAddressesRequestBody) GetFirst() string`

GetFirst returns the First field if non-nil, zero value otherwise.

### GetFirstOk

`func (o *IPAMAddAddressesRequestBody) GetFirstOk() (*string, bool)`

GetFirstOk returns a tuple with the First field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirst

`func (o *IPAMAddAddressesRequestBody) SetFirst(v string)`

SetFirst sets First field to given value.


### GetKind

`func (o *IPAMAddAddressesRequestBody) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *IPAMAddAddressesRequestBody) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *IPAMAddAddressesRequestBody) SetKind(v string)`

SetKind sets Kind field to given value.


### GetLast

`func (o *IPAMAddAddressesRequestBody) GetLast() string`

GetLast returns the Last field if non-nil, zero value otherwise.

### GetLastOk

`func (o *IPAMAddAddressesRequestBody) GetLastOk() (*string, bool)`

GetLastOk returns a tuple with the Last field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLast

`func (o *IPAMAddAddressesRequestBody) SetLast(v string)`

SetLast sets Last field to given value.

### HasLast

`func (o *IPAMAddAddressesRequestBody) HasLast() bool`

HasLast returns a boolean if a field has been set.

### GetMac

`func (o *IPAMAddAddressesRequestBody) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *IPAMAddAddressesRequestBody) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *IPAMAddAddressesRequestBody) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *IPAMAddAddressesRequestBody) HasMac() bool`

HasMac returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


