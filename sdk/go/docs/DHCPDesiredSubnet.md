# DHCPDesiredSubnet

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cidr** | **string** |  | 
**DnsServers** | **[]string** |  | 
**Gateway** | Pointer to **string** |  | [optional] 
**Id** | **int64** | Kea&#39;s subnet id. Never reused within the network. | 
**LeaseSeconds** | **int64** |  | 
**Pools** | [**[]DHCPDesiredPool**](DHCPDesiredPool.md) |  | 
**RebindSeconds** | **int64** |  | 
**RenewSeconds** | **int64** |  | 
**Reservations** | [**[]DHCPDesiredReservation**](DHCPDesiredReservation.md) |  | 

## Methods

### NewDHCPDesiredSubnet

`func NewDHCPDesiredSubnet(cidr string, dnsServers []string, id int64, leaseSeconds int64, pools []DHCPDesiredPool, rebindSeconds int64, renewSeconds int64, reservations []DHCPDesiredReservation, ) *DHCPDesiredSubnet`

NewDHCPDesiredSubnet instantiates a new DHCPDesiredSubnet object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPDesiredSubnetWithDefaults

`func NewDHCPDesiredSubnetWithDefaults() *DHCPDesiredSubnet`

NewDHCPDesiredSubnetWithDefaults instantiates a new DHCPDesiredSubnet object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCidr

`func (o *DHCPDesiredSubnet) GetCidr() string`

GetCidr returns the Cidr field if non-nil, zero value otherwise.

### GetCidrOk

`func (o *DHCPDesiredSubnet) GetCidrOk() (*string, bool)`

GetCidrOk returns a tuple with the Cidr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCidr

`func (o *DHCPDesiredSubnet) SetCidr(v string)`

SetCidr sets Cidr field to given value.


### GetDnsServers

`func (o *DHCPDesiredSubnet) GetDnsServers() []string`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *DHCPDesiredSubnet) GetDnsServersOk() (*[]string, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *DHCPDesiredSubnet) SetDnsServers(v []string)`

SetDnsServers sets DnsServers field to given value.


### SetDnsServersNil

`func (o *DHCPDesiredSubnet) SetDnsServersNil(b bool)`

 SetDnsServersNil sets the value for DnsServers to be an explicit nil

### UnsetDnsServers
`func (o *DHCPDesiredSubnet) UnsetDnsServers()`

UnsetDnsServers ensures that no value is present for DnsServers, not even an explicit nil
### GetGateway

`func (o *DHCPDesiredSubnet) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *DHCPDesiredSubnet) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *DHCPDesiredSubnet) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *DHCPDesiredSubnet) HasGateway() bool`

HasGateway returns a boolean if a field has been set.

### GetId

`func (o *DHCPDesiredSubnet) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DHCPDesiredSubnet) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DHCPDesiredSubnet) SetId(v int64)`

SetId sets Id field to given value.


### GetLeaseSeconds

`func (o *DHCPDesiredSubnet) GetLeaseSeconds() int64`

GetLeaseSeconds returns the LeaseSeconds field if non-nil, zero value otherwise.

### GetLeaseSecondsOk

`func (o *DHCPDesiredSubnet) GetLeaseSecondsOk() (*int64, bool)`

GetLeaseSecondsOk returns a tuple with the LeaseSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeaseSeconds

`func (o *DHCPDesiredSubnet) SetLeaseSeconds(v int64)`

SetLeaseSeconds sets LeaseSeconds field to given value.


### GetPools

`func (o *DHCPDesiredSubnet) GetPools() []DHCPDesiredPool`

GetPools returns the Pools field if non-nil, zero value otherwise.

### GetPoolsOk

`func (o *DHCPDesiredSubnet) GetPoolsOk() (*[]DHCPDesiredPool, bool)`

GetPoolsOk returns a tuple with the Pools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPools

`func (o *DHCPDesiredSubnet) SetPools(v []DHCPDesiredPool)`

SetPools sets Pools field to given value.


### SetPoolsNil

`func (o *DHCPDesiredSubnet) SetPoolsNil(b bool)`

 SetPoolsNil sets the value for Pools to be an explicit nil

### UnsetPools
`func (o *DHCPDesiredSubnet) UnsetPools()`

UnsetPools ensures that no value is present for Pools, not even an explicit nil
### GetRebindSeconds

`func (o *DHCPDesiredSubnet) GetRebindSeconds() int64`

GetRebindSeconds returns the RebindSeconds field if non-nil, zero value otherwise.

### GetRebindSecondsOk

`func (o *DHCPDesiredSubnet) GetRebindSecondsOk() (*int64, bool)`

GetRebindSecondsOk returns a tuple with the RebindSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebindSeconds

`func (o *DHCPDesiredSubnet) SetRebindSeconds(v int64)`

SetRebindSeconds sets RebindSeconds field to given value.


### GetRenewSeconds

`func (o *DHCPDesiredSubnet) GetRenewSeconds() int64`

GetRenewSeconds returns the RenewSeconds field if non-nil, zero value otherwise.

### GetRenewSecondsOk

`func (o *DHCPDesiredSubnet) GetRenewSecondsOk() (*int64, bool)`

GetRenewSecondsOk returns a tuple with the RenewSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewSeconds

`func (o *DHCPDesiredSubnet) SetRenewSeconds(v int64)`

SetRenewSeconds sets RenewSeconds field to given value.


### GetReservations

`func (o *DHCPDesiredSubnet) GetReservations() []DHCPDesiredReservation`

GetReservations returns the Reservations field if non-nil, zero value otherwise.

### GetReservationsOk

`func (o *DHCPDesiredSubnet) GetReservationsOk() (*[]DHCPDesiredReservation, bool)`

GetReservationsOk returns a tuple with the Reservations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReservations

`func (o *DHCPDesiredSubnet) SetReservations(v []DHCPDesiredReservation)`

SetReservations sets Reservations field to given value.


### SetReservationsNil

`func (o *DHCPDesiredSubnet) SetReservationsNil(b bool)`

 SetReservationsNil sets the value for Reservations to be an explicit nil

### UnsetReservations
`func (o *DHCPDesiredSubnet) UnsetReservations()`

UnsetReservations ensures that no value is present for Reservations, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


