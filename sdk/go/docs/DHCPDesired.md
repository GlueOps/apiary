# DHCPDesired

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BootFile** | Pointer to **string** | Offered to UEFI x86-64 clients; only ever set on a guarded network. | [optional] 
**Bridge** | **string** | The host bridge Kea listens on. | 
**Ha** | Pointer to [**DHCPDesiredHA**](DHCPDesiredHA.md) | Present when this server is one of a ready hot-standby pair. | [optional] 
**MacPrefix** | Pointer to **string** | When set, pools and network boot answer only clients whose MAC starts with these three octets. | [optional] 
**NetworkId** | **string** |  | 
**NextServer** | Pointer to **string** |  | [optional] 
**ServerIdentifier** | Pointer to **string** |  | [optional] 
**Subnets** | [**[]DHCPDesiredSubnet**](DHCPDesiredSubnet.md) |  | 

## Methods

### NewDHCPDesired

`func NewDHCPDesired(bridge string, networkId string, subnets []DHCPDesiredSubnet, ) *DHCPDesired`

NewDHCPDesired instantiates a new DHCPDesired object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPDesiredWithDefaults

`func NewDHCPDesiredWithDefaults() *DHCPDesired`

NewDHCPDesiredWithDefaults instantiates a new DHCPDesired object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBootFile

`func (o *DHCPDesired) GetBootFile() string`

GetBootFile returns the BootFile field if non-nil, zero value otherwise.

### GetBootFileOk

`func (o *DHCPDesired) GetBootFileOk() (*string, bool)`

GetBootFileOk returns a tuple with the BootFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBootFile

`func (o *DHCPDesired) SetBootFile(v string)`

SetBootFile sets BootFile field to given value.

### HasBootFile

`func (o *DHCPDesired) HasBootFile() bool`

HasBootFile returns a boolean if a field has been set.

### GetBridge

`func (o *DHCPDesired) GetBridge() string`

GetBridge returns the Bridge field if non-nil, zero value otherwise.

### GetBridgeOk

`func (o *DHCPDesired) GetBridgeOk() (*string, bool)`

GetBridgeOk returns a tuple with the Bridge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBridge

`func (o *DHCPDesired) SetBridge(v string)`

SetBridge sets Bridge field to given value.


### GetHa

`func (o *DHCPDesired) GetHa() DHCPDesiredHA`

GetHa returns the Ha field if non-nil, zero value otherwise.

### GetHaOk

`func (o *DHCPDesired) GetHaOk() (*DHCPDesiredHA, bool)`

GetHaOk returns a tuple with the Ha field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHa

`func (o *DHCPDesired) SetHa(v DHCPDesiredHA)`

SetHa sets Ha field to given value.

### HasHa

`func (o *DHCPDesired) HasHa() bool`

HasHa returns a boolean if a field has been set.

### GetMacPrefix

`func (o *DHCPDesired) GetMacPrefix() string`

GetMacPrefix returns the MacPrefix field if non-nil, zero value otherwise.

### GetMacPrefixOk

`func (o *DHCPDesired) GetMacPrefixOk() (*string, bool)`

GetMacPrefixOk returns a tuple with the MacPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacPrefix

`func (o *DHCPDesired) SetMacPrefix(v string)`

SetMacPrefix sets MacPrefix field to given value.

### HasMacPrefix

`func (o *DHCPDesired) HasMacPrefix() bool`

HasMacPrefix returns a boolean if a field has been set.

### GetNetworkId

`func (o *DHCPDesired) GetNetworkId() string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *DHCPDesired) GetNetworkIdOk() (*string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *DHCPDesired) SetNetworkId(v string)`

SetNetworkId sets NetworkId field to given value.


### GetNextServer

`func (o *DHCPDesired) GetNextServer() string`

GetNextServer returns the NextServer field if non-nil, zero value otherwise.

### GetNextServerOk

`func (o *DHCPDesired) GetNextServerOk() (*string, bool)`

GetNextServerOk returns a tuple with the NextServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextServer

`func (o *DHCPDesired) SetNextServer(v string)`

SetNextServer sets NextServer field to given value.

### HasNextServer

`func (o *DHCPDesired) HasNextServer() bool`

HasNextServer returns a boolean if a field has been set.

### GetServerIdentifier

`func (o *DHCPDesired) GetServerIdentifier() string`

GetServerIdentifier returns the ServerIdentifier field if non-nil, zero value otherwise.

### GetServerIdentifierOk

`func (o *DHCPDesired) GetServerIdentifierOk() (*string, bool)`

GetServerIdentifierOk returns a tuple with the ServerIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIdentifier

`func (o *DHCPDesired) SetServerIdentifier(v string)`

SetServerIdentifier sets ServerIdentifier field to given value.

### HasServerIdentifier

`func (o *DHCPDesired) HasServerIdentifier() bool`

HasServerIdentifier returns a boolean if a field has been set.

### GetSubnets

`func (o *DHCPDesired) GetSubnets() []DHCPDesiredSubnet`

GetSubnets returns the Subnets field if non-nil, zero value otherwise.

### GetSubnetsOk

`func (o *DHCPDesired) GetSubnetsOk() (*[]DHCPDesiredSubnet, bool)`

GetSubnetsOk returns a tuple with the Subnets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnets

`func (o *DHCPDesired) SetSubnets(v []DHCPDesiredSubnet)`

SetSubnets sets Subnets field to given value.


### SetSubnetsNil

`func (o *DHCPDesired) SetSubnetsNil(b bool)`

 SetSubnetsNil sets the value for Subnets to be an explicit nil

### UnsetSubnets
`func (o *DHCPDesired) UnsetSubnets()`

UnsetSubnets ensures that no value is present for Subnets, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


