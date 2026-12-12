# IPAMAddressView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignedTo** | Pointer to **string** |  | [optional] 
**Id** | **string** |  | 
**InUse** | **bool** |  | 
**Ip** | **string** |  | 
**Kind** | **string** |  | 
**Mac** | Pointer to **string** |  | [optional] 

## Methods

### NewIPAMAddressView

`func NewIPAMAddressView(id string, inUse bool, ip string, kind string, ) *IPAMAddressView`

NewIPAMAddressView instantiates a new IPAMAddressView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMAddressViewWithDefaults

`func NewIPAMAddressViewWithDefaults() *IPAMAddressView`

NewIPAMAddressViewWithDefaults instantiates a new IPAMAddressView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignedTo

`func (o *IPAMAddressView) GetAssignedTo() string`

GetAssignedTo returns the AssignedTo field if non-nil, zero value otherwise.

### GetAssignedToOk

`func (o *IPAMAddressView) GetAssignedToOk() (*string, bool)`

GetAssignedToOk returns a tuple with the AssignedTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignedTo

`func (o *IPAMAddressView) SetAssignedTo(v string)`

SetAssignedTo sets AssignedTo field to given value.

### HasAssignedTo

`func (o *IPAMAddressView) HasAssignedTo() bool`

HasAssignedTo returns a boolean if a field has been set.

### GetId

`func (o *IPAMAddressView) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IPAMAddressView) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IPAMAddressView) SetId(v string)`

SetId sets Id field to given value.


### GetInUse

`func (o *IPAMAddressView) GetInUse() bool`

GetInUse returns the InUse field if non-nil, zero value otherwise.

### GetInUseOk

`func (o *IPAMAddressView) GetInUseOk() (*bool, bool)`

GetInUseOk returns a tuple with the InUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInUse

`func (o *IPAMAddressView) SetInUse(v bool)`

SetInUse sets InUse field to given value.


### GetIp

`func (o *IPAMAddressView) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *IPAMAddressView) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *IPAMAddressView) SetIp(v string)`

SetIp sets Ip field to given value.


### GetKind

`func (o *IPAMAddressView) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *IPAMAddressView) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *IPAMAddressView) SetKind(v string)`

SetKind sets Kind field to given value.


### GetMac

`func (o *IPAMAddressView) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *IPAMAddressView) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *IPAMAddressView) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *IPAMAddressView) HasMac() bool`

HasMac returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


