# DHCPSubnetSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**DnsServers** | **[]string** |  | 
**LeaseSeconds** | Pointer to **int64** | One of the list endpoint&#39;s lease_options. | [optional] [default to 3600]
**Pools** | Pointer to [**[]DHCPPool**](DHCPPool.md) |  | [optional] 

## Methods

### NewDHCPSubnetSettings

`func NewDHCPSubnetSettings(dnsServers []string, ) *DHCPSubnetSettings`

NewDHCPSubnetSettings instantiates a new DHCPSubnetSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPSubnetSettingsWithDefaults

`func NewDHCPSubnetSettingsWithDefaults() *DHCPSubnetSettings`

NewDHCPSubnetSettingsWithDefaults instantiates a new DHCPSubnetSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *DHCPSubnetSettings) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *DHCPSubnetSettings) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *DHCPSubnetSettings) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *DHCPSubnetSettings) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDnsServers

`func (o *DHCPSubnetSettings) GetDnsServers() []string`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *DHCPSubnetSettings) GetDnsServersOk() (*[]string, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *DHCPSubnetSettings) SetDnsServers(v []string)`

SetDnsServers sets DnsServers field to given value.


### SetDnsServersNil

`func (o *DHCPSubnetSettings) SetDnsServersNil(b bool)`

 SetDnsServersNil sets the value for DnsServers to be an explicit nil

### UnsetDnsServers
`func (o *DHCPSubnetSettings) UnsetDnsServers()`

UnsetDnsServers ensures that no value is present for DnsServers, not even an explicit nil
### GetLeaseSeconds

`func (o *DHCPSubnetSettings) GetLeaseSeconds() int64`

GetLeaseSeconds returns the LeaseSeconds field if non-nil, zero value otherwise.

### GetLeaseSecondsOk

`func (o *DHCPSubnetSettings) GetLeaseSecondsOk() (*int64, bool)`

GetLeaseSecondsOk returns a tuple with the LeaseSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeaseSeconds

`func (o *DHCPSubnetSettings) SetLeaseSeconds(v int64)`

SetLeaseSeconds sets LeaseSeconds field to given value.

### HasLeaseSeconds

`func (o *DHCPSubnetSettings) HasLeaseSeconds() bool`

HasLeaseSeconds returns a boolean if a field has been set.

### GetPools

`func (o *DHCPSubnetSettings) GetPools() []DHCPPool`

GetPools returns the Pools field if non-nil, zero value otherwise.

### GetPoolsOk

`func (o *DHCPSubnetSettings) GetPoolsOk() (*[]DHCPPool, bool)`

GetPoolsOk returns a tuple with the Pools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPools

`func (o *DHCPSubnetSettings) SetPools(v []DHCPPool)`

SetPools sets Pools field to given value.

### HasPools

`func (o *DHCPSubnetSettings) HasPools() bool`

HasPools returns a boolean if a field has been set.

### SetPoolsNil

`func (o *DHCPSubnetSettings) SetPoolsNil(b bool)`

 SetPoolsNil sets the value for Pools to be an explicit nil

### UnsetPools
`func (o *DHCPSubnetSettings) UnsetPools()`

UnsetPools ensures that no value is present for Pools, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


