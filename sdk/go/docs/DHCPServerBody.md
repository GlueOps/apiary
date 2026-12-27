# DHCPServerBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bridge** | Pointer to **string** | Overrides the network&#39;s. | [optional] 
**HaAddress** | Pointer to **string** | Where the partner reaches this server&#39;s HA listener, on TCP 8001. Must be an address on this host. Required for a pair. | [optional] 
**HypervisorId** | **string** |  | 
**NextServer** | Pointer to **string** | Overrides the network&#39;s. | [optional] 
**Role** | **string** |  | 
**ServerIdentifier** | Pointer to **string** | Overrides the network&#39;s. | [optional] 

## Methods

### NewDHCPServerBody

`func NewDHCPServerBody(hypervisorId string, role string, ) *DHCPServerBody`

NewDHCPServerBody instantiates a new DHCPServerBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPServerBodyWithDefaults

`func NewDHCPServerBodyWithDefaults() *DHCPServerBody`

NewDHCPServerBodyWithDefaults instantiates a new DHCPServerBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBridge

`func (o *DHCPServerBody) GetBridge() string`

GetBridge returns the Bridge field if non-nil, zero value otherwise.

### GetBridgeOk

`func (o *DHCPServerBody) GetBridgeOk() (*string, bool)`

GetBridgeOk returns a tuple with the Bridge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBridge

`func (o *DHCPServerBody) SetBridge(v string)`

SetBridge sets Bridge field to given value.

### HasBridge

`func (o *DHCPServerBody) HasBridge() bool`

HasBridge returns a boolean if a field has been set.

### GetHaAddress

`func (o *DHCPServerBody) GetHaAddress() string`

GetHaAddress returns the HaAddress field if non-nil, zero value otherwise.

### GetHaAddressOk

`func (o *DHCPServerBody) GetHaAddressOk() (*string, bool)`

GetHaAddressOk returns a tuple with the HaAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHaAddress

`func (o *DHCPServerBody) SetHaAddress(v string)`

SetHaAddress sets HaAddress field to given value.

### HasHaAddress

`func (o *DHCPServerBody) HasHaAddress() bool`

HasHaAddress returns a boolean if a field has been set.

### GetHypervisorId

`func (o *DHCPServerBody) GetHypervisorId() string`

GetHypervisorId returns the HypervisorId field if non-nil, zero value otherwise.

### GetHypervisorIdOk

`func (o *DHCPServerBody) GetHypervisorIdOk() (*string, bool)`

GetHypervisorIdOk returns a tuple with the HypervisorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHypervisorId

`func (o *DHCPServerBody) SetHypervisorId(v string)`

SetHypervisorId sets HypervisorId field to given value.


### GetNextServer

`func (o *DHCPServerBody) GetNextServer() string`

GetNextServer returns the NextServer field if non-nil, zero value otherwise.

### GetNextServerOk

`func (o *DHCPServerBody) GetNextServerOk() (*string, bool)`

GetNextServerOk returns a tuple with the NextServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextServer

`func (o *DHCPServerBody) SetNextServer(v string)`

SetNextServer sets NextServer field to given value.

### HasNextServer

`func (o *DHCPServerBody) HasNextServer() bool`

HasNextServer returns a boolean if a field has been set.

### GetRole

`func (o *DHCPServerBody) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *DHCPServerBody) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *DHCPServerBody) SetRole(v string)`

SetRole sets Role field to given value.


### GetServerIdentifier

`func (o *DHCPServerBody) GetServerIdentifier() string`

GetServerIdentifier returns the ServerIdentifier field if non-nil, zero value otherwise.

### GetServerIdentifierOk

`func (o *DHCPServerBody) GetServerIdentifierOk() (*string, bool)`

GetServerIdentifierOk returns a tuple with the ServerIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIdentifier

`func (o *DHCPServerBody) SetServerIdentifier(v string)`

SetServerIdentifier sets ServerIdentifier field to given value.

### HasServerIdentifier

`func (o *DHCPServerBody) HasServerIdentifier() bool`

HasServerIdentifier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


