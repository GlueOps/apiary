# DHCPServerView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bridge** | Pointer to **string** | Overrides the network&#39;s. | [optional] 
**HaAddress** | Pointer to **string** | Where the peer reaches this server for lease sync. Required for a pair. | [optional] 
**HypervisorId** | **string** |  | 
**HypervisorName** | **string** |  | 
**InSync** | **bool** | The agent serves exactly what is desired now. Always false for a standby until HA exists. | 
**NextServer** | Pointer to **string** | Overrides the network&#39;s. | [optional] 
**Role** | **string** |  | 
**ServerIdentifier** | Pointer to **string** | Overrides the network&#39;s. | [optional] 
**Status** | Pointer to **string** | Empty until the agent reports. | [optional] 
**StatusAt** | Pointer to **time.Time** | When the status last changed. | [optional] 
**StatusDetail** | Pointer to **string** |  | [optional] 

## Methods

### NewDHCPServerView

`func NewDHCPServerView(hypervisorId string, hypervisorName string, inSync bool, role string, ) *DHCPServerView`

NewDHCPServerView instantiates a new DHCPServerView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPServerViewWithDefaults

`func NewDHCPServerViewWithDefaults() *DHCPServerView`

NewDHCPServerViewWithDefaults instantiates a new DHCPServerView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBridge

`func (o *DHCPServerView) GetBridge() string`

GetBridge returns the Bridge field if non-nil, zero value otherwise.

### GetBridgeOk

`func (o *DHCPServerView) GetBridgeOk() (*string, bool)`

GetBridgeOk returns a tuple with the Bridge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBridge

`func (o *DHCPServerView) SetBridge(v string)`

SetBridge sets Bridge field to given value.

### HasBridge

`func (o *DHCPServerView) HasBridge() bool`

HasBridge returns a boolean if a field has been set.

### GetHaAddress

`func (o *DHCPServerView) GetHaAddress() string`

GetHaAddress returns the HaAddress field if non-nil, zero value otherwise.

### GetHaAddressOk

`func (o *DHCPServerView) GetHaAddressOk() (*string, bool)`

GetHaAddressOk returns a tuple with the HaAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHaAddress

`func (o *DHCPServerView) SetHaAddress(v string)`

SetHaAddress sets HaAddress field to given value.

### HasHaAddress

`func (o *DHCPServerView) HasHaAddress() bool`

HasHaAddress returns a boolean if a field has been set.

### GetHypervisorId

`func (o *DHCPServerView) GetHypervisorId() string`

GetHypervisorId returns the HypervisorId field if non-nil, zero value otherwise.

### GetHypervisorIdOk

`func (o *DHCPServerView) GetHypervisorIdOk() (*string, bool)`

GetHypervisorIdOk returns a tuple with the HypervisorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHypervisorId

`func (o *DHCPServerView) SetHypervisorId(v string)`

SetHypervisorId sets HypervisorId field to given value.


### GetHypervisorName

`func (o *DHCPServerView) GetHypervisorName() string`

GetHypervisorName returns the HypervisorName field if non-nil, zero value otherwise.

### GetHypervisorNameOk

`func (o *DHCPServerView) GetHypervisorNameOk() (*string, bool)`

GetHypervisorNameOk returns a tuple with the HypervisorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHypervisorName

`func (o *DHCPServerView) SetHypervisorName(v string)`

SetHypervisorName sets HypervisorName field to given value.


### GetInSync

`func (o *DHCPServerView) GetInSync() bool`

GetInSync returns the InSync field if non-nil, zero value otherwise.

### GetInSyncOk

`func (o *DHCPServerView) GetInSyncOk() (*bool, bool)`

GetInSyncOk returns a tuple with the InSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInSync

`func (o *DHCPServerView) SetInSync(v bool)`

SetInSync sets InSync field to given value.


### GetNextServer

`func (o *DHCPServerView) GetNextServer() string`

GetNextServer returns the NextServer field if non-nil, zero value otherwise.

### GetNextServerOk

`func (o *DHCPServerView) GetNextServerOk() (*string, bool)`

GetNextServerOk returns a tuple with the NextServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextServer

`func (o *DHCPServerView) SetNextServer(v string)`

SetNextServer sets NextServer field to given value.

### HasNextServer

`func (o *DHCPServerView) HasNextServer() bool`

HasNextServer returns a boolean if a field has been set.

### GetRole

`func (o *DHCPServerView) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *DHCPServerView) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *DHCPServerView) SetRole(v string)`

SetRole sets Role field to given value.


### GetServerIdentifier

`func (o *DHCPServerView) GetServerIdentifier() string`

GetServerIdentifier returns the ServerIdentifier field if non-nil, zero value otherwise.

### GetServerIdentifierOk

`func (o *DHCPServerView) GetServerIdentifierOk() (*string, bool)`

GetServerIdentifierOk returns a tuple with the ServerIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIdentifier

`func (o *DHCPServerView) SetServerIdentifier(v string)`

SetServerIdentifier sets ServerIdentifier field to given value.

### HasServerIdentifier

`func (o *DHCPServerView) HasServerIdentifier() bool`

HasServerIdentifier returns a boolean if a field has been set.

### GetStatus

`func (o *DHCPServerView) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DHCPServerView) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DHCPServerView) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DHCPServerView) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusAt

`func (o *DHCPServerView) GetStatusAt() time.Time`

GetStatusAt returns the StatusAt field if non-nil, zero value otherwise.

### GetStatusAtOk

`func (o *DHCPServerView) GetStatusAtOk() (*time.Time, bool)`

GetStatusAtOk returns a tuple with the StatusAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusAt

`func (o *DHCPServerView) SetStatusAt(v time.Time)`

SetStatusAt sets StatusAt field to given value.

### HasStatusAt

`func (o *DHCPServerView) HasStatusAt() bool`

HasStatusAt returns a boolean if a field has been set.

### GetStatusDetail

`func (o *DHCPServerView) GetStatusDetail() string`

GetStatusDetail returns the StatusDetail field if non-nil, zero value otherwise.

### GetStatusDetailOk

`func (o *DHCPServerView) GetStatusDetailOk() (*string, bool)`

GetStatusDetailOk returns a tuple with the StatusDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusDetail

`func (o *DHCPServerView) SetStatusDetail(v string)`

SetStatusDetail sets StatusDetail field to given value.

### HasStatusDetail

`func (o *DHCPServerView) HasStatusDetail() bool`

HasStatusDetail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


