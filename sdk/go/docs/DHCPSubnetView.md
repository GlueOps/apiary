# DHCPSubnetView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DnsServers** | **[]string** |  | 
**KeaId** | **int64** |  | 
**LeaseSeconds** | **int64** |  | 
**Pools** | [**[]DHCPPool**](DHCPPool.md) |  | 
**RebindSeconds** | **int64** |  | 
**RenewSeconds** | **int64** |  | 

## Methods

### NewDHCPSubnetView

`func NewDHCPSubnetView(dnsServers []string, keaId int64, leaseSeconds int64, pools []DHCPPool, rebindSeconds int64, renewSeconds int64, ) *DHCPSubnetView`

NewDHCPSubnetView instantiates a new DHCPSubnetView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPSubnetViewWithDefaults

`func NewDHCPSubnetViewWithDefaults() *DHCPSubnetView`

NewDHCPSubnetViewWithDefaults instantiates a new DHCPSubnetView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDnsServers

`func (o *DHCPSubnetView) GetDnsServers() []string`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *DHCPSubnetView) GetDnsServersOk() (*[]string, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *DHCPSubnetView) SetDnsServers(v []string)`

SetDnsServers sets DnsServers field to given value.


### SetDnsServersNil

`func (o *DHCPSubnetView) SetDnsServersNil(b bool)`

 SetDnsServersNil sets the value for DnsServers to be an explicit nil

### UnsetDnsServers
`func (o *DHCPSubnetView) UnsetDnsServers()`

UnsetDnsServers ensures that no value is present for DnsServers, not even an explicit nil
### GetKeaId

`func (o *DHCPSubnetView) GetKeaId() int64`

GetKeaId returns the KeaId field if non-nil, zero value otherwise.

### GetKeaIdOk

`func (o *DHCPSubnetView) GetKeaIdOk() (*int64, bool)`

GetKeaIdOk returns a tuple with the KeaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeaId

`func (o *DHCPSubnetView) SetKeaId(v int64)`

SetKeaId sets KeaId field to given value.


### GetLeaseSeconds

`func (o *DHCPSubnetView) GetLeaseSeconds() int64`

GetLeaseSeconds returns the LeaseSeconds field if non-nil, zero value otherwise.

### GetLeaseSecondsOk

`func (o *DHCPSubnetView) GetLeaseSecondsOk() (*int64, bool)`

GetLeaseSecondsOk returns a tuple with the LeaseSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeaseSeconds

`func (o *DHCPSubnetView) SetLeaseSeconds(v int64)`

SetLeaseSeconds sets LeaseSeconds field to given value.


### GetPools

`func (o *DHCPSubnetView) GetPools() []DHCPPool`

GetPools returns the Pools field if non-nil, zero value otherwise.

### GetPoolsOk

`func (o *DHCPSubnetView) GetPoolsOk() (*[]DHCPPool, bool)`

GetPoolsOk returns a tuple with the Pools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPools

`func (o *DHCPSubnetView) SetPools(v []DHCPPool)`

SetPools sets Pools field to given value.


### SetPoolsNil

`func (o *DHCPSubnetView) SetPoolsNil(b bool)`

 SetPoolsNil sets the value for Pools to be an explicit nil

### UnsetPools
`func (o *DHCPSubnetView) UnsetPools()`

UnsetPools ensures that no value is present for Pools, not even an explicit nil
### GetRebindSeconds

`func (o *DHCPSubnetView) GetRebindSeconds() int64`

GetRebindSeconds returns the RebindSeconds field if non-nil, zero value otherwise.

### GetRebindSecondsOk

`func (o *DHCPSubnetView) GetRebindSecondsOk() (*int64, bool)`

GetRebindSecondsOk returns a tuple with the RebindSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebindSeconds

`func (o *DHCPSubnetView) SetRebindSeconds(v int64)`

SetRebindSeconds sets RebindSeconds field to given value.


### GetRenewSeconds

`func (o *DHCPSubnetView) GetRenewSeconds() int64`

GetRenewSeconds returns the RenewSeconds field if non-nil, zero value otherwise.

### GetRenewSecondsOk

`func (o *DHCPSubnetView) GetRenewSecondsOk() (*int64, bool)`

GetRenewSecondsOk returns a tuple with the RenewSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewSeconds

`func (o *DHCPSubnetView) SetRenewSeconds(v int64)`

SetRenewSeconds sets RenewSeconds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


