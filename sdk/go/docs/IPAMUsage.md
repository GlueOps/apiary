# IPAMUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Free** | **int64** |  | 
**Gateway** | **int64** |  | 
**Held** | **int64** |  | 
**Pool** | **int64** | What DHCP pools could lease to anyone. | 
**PoolLeased** | **int64** | Of the pool, what the primary DHCP server last reported as leased. | 
**Reserved** | **int64** | DHCP addresses handed to a MAC. | 
**ReservedInUse** | **int64** | Of those, how many a VM has. | 
**Static** | **int64** |  | 
**Usable** | **int64** | Every address but the block&#39;s first and last. | 
**Used** | **int64** | Gateway, static, reserved addresses a VM has, and leased pool addresses. | 

## Methods

### NewIPAMUsage

`func NewIPAMUsage(free int64, gateway int64, held int64, pool int64, poolLeased int64, reserved int64, reservedInUse int64, static int64, usable int64, used int64, ) *IPAMUsage`

NewIPAMUsage instantiates a new IPAMUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMUsageWithDefaults

`func NewIPAMUsageWithDefaults() *IPAMUsage`

NewIPAMUsageWithDefaults instantiates a new IPAMUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFree

`func (o *IPAMUsage) GetFree() int64`

GetFree returns the Free field if non-nil, zero value otherwise.

### GetFreeOk

`func (o *IPAMUsage) GetFreeOk() (*int64, bool)`

GetFreeOk returns a tuple with the Free field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFree

`func (o *IPAMUsage) SetFree(v int64)`

SetFree sets Free field to given value.


### GetGateway

`func (o *IPAMUsage) GetGateway() int64`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *IPAMUsage) GetGatewayOk() (*int64, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *IPAMUsage) SetGateway(v int64)`

SetGateway sets Gateway field to given value.


### GetHeld

`func (o *IPAMUsage) GetHeld() int64`

GetHeld returns the Held field if non-nil, zero value otherwise.

### GetHeldOk

`func (o *IPAMUsage) GetHeldOk() (*int64, bool)`

GetHeldOk returns a tuple with the Held field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeld

`func (o *IPAMUsage) SetHeld(v int64)`

SetHeld sets Held field to given value.


### GetPool

`func (o *IPAMUsage) GetPool() int64`

GetPool returns the Pool field if non-nil, zero value otherwise.

### GetPoolOk

`func (o *IPAMUsage) GetPoolOk() (*int64, bool)`

GetPoolOk returns a tuple with the Pool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPool

`func (o *IPAMUsage) SetPool(v int64)`

SetPool sets Pool field to given value.


### GetPoolLeased

`func (o *IPAMUsage) GetPoolLeased() int64`

GetPoolLeased returns the PoolLeased field if non-nil, zero value otherwise.

### GetPoolLeasedOk

`func (o *IPAMUsage) GetPoolLeasedOk() (*int64, bool)`

GetPoolLeasedOk returns a tuple with the PoolLeased field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolLeased

`func (o *IPAMUsage) SetPoolLeased(v int64)`

SetPoolLeased sets PoolLeased field to given value.


### GetReserved

`func (o *IPAMUsage) GetReserved() int64`

GetReserved returns the Reserved field if non-nil, zero value otherwise.

### GetReservedOk

`func (o *IPAMUsage) GetReservedOk() (*int64, bool)`

GetReservedOk returns a tuple with the Reserved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReserved

`func (o *IPAMUsage) SetReserved(v int64)`

SetReserved sets Reserved field to given value.


### GetReservedInUse

`func (o *IPAMUsage) GetReservedInUse() int64`

GetReservedInUse returns the ReservedInUse field if non-nil, zero value otherwise.

### GetReservedInUseOk

`func (o *IPAMUsage) GetReservedInUseOk() (*int64, bool)`

GetReservedInUseOk returns a tuple with the ReservedInUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReservedInUse

`func (o *IPAMUsage) SetReservedInUse(v int64)`

SetReservedInUse sets ReservedInUse field to given value.


### GetStatic

`func (o *IPAMUsage) GetStatic() int64`

GetStatic returns the Static field if non-nil, zero value otherwise.

### GetStaticOk

`func (o *IPAMUsage) GetStaticOk() (*int64, bool)`

GetStaticOk returns a tuple with the Static field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatic

`func (o *IPAMUsage) SetStatic(v int64)`

SetStatic sets Static field to given value.


### GetUsable

`func (o *IPAMUsage) GetUsable() int64`

GetUsable returns the Usable field if non-nil, zero value otherwise.

### GetUsableOk

`func (o *IPAMUsage) GetUsableOk() (*int64, bool)`

GetUsableOk returns a tuple with the Usable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsable

`func (o *IPAMUsage) SetUsable(v int64)`

SetUsable sets Usable field to given value.


### GetUsed

`func (o *IPAMUsage) GetUsed() int64`

GetUsed returns the Used field if non-nil, zero value otherwise.

### GetUsedOk

`func (o *IPAMUsage) GetUsedOk() (*int64, bool)`

GetUsedOk returns a tuple with the Used field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsed

`func (o *IPAMUsage) SetUsed(v int64)`

SetUsed sets Used field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


