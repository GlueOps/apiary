# DHCPSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**BootFile** | Pointer to **string** | Offered to UEFI x86-64 clients. | [optional] 
**Bridge** | Pointer to **string** | The host bridge Kea listens on. It needs an IPv4 address of some kind, not necessarily in a served block, or Kea cannot open a socket on it. | [optional] [default to "vmbr_public"]
**MacFilter** | Pointer to **bool** | Ignore any client whose MAC does not start with the network&#39;s prefix. | [optional] 
**NextServer** | Pointer to **string** | Where network boot fetches its file from. | [optional] 
**ServerIdentifier** | Pointer to **string** | The DHCP server identifier option. Empty lets Kea choose. | [optional] 

## Methods

### NewDHCPSettings

`func NewDHCPSettings() *DHCPSettings`

NewDHCPSettings instantiates a new DHCPSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPSettingsWithDefaults

`func NewDHCPSettingsWithDefaults() *DHCPSettings`

NewDHCPSettingsWithDefaults instantiates a new DHCPSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *DHCPSettings) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *DHCPSettings) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *DHCPSettings) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *DHCPSettings) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetBootFile

`func (o *DHCPSettings) GetBootFile() string`

GetBootFile returns the BootFile field if non-nil, zero value otherwise.

### GetBootFileOk

`func (o *DHCPSettings) GetBootFileOk() (*string, bool)`

GetBootFileOk returns a tuple with the BootFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBootFile

`func (o *DHCPSettings) SetBootFile(v string)`

SetBootFile sets BootFile field to given value.

### HasBootFile

`func (o *DHCPSettings) HasBootFile() bool`

HasBootFile returns a boolean if a field has been set.

### GetBridge

`func (o *DHCPSettings) GetBridge() string`

GetBridge returns the Bridge field if non-nil, zero value otherwise.

### GetBridgeOk

`func (o *DHCPSettings) GetBridgeOk() (*string, bool)`

GetBridgeOk returns a tuple with the Bridge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBridge

`func (o *DHCPSettings) SetBridge(v string)`

SetBridge sets Bridge field to given value.

### HasBridge

`func (o *DHCPSettings) HasBridge() bool`

HasBridge returns a boolean if a field has been set.

### GetMacFilter

`func (o *DHCPSettings) GetMacFilter() bool`

GetMacFilter returns the MacFilter field if non-nil, zero value otherwise.

### GetMacFilterOk

`func (o *DHCPSettings) GetMacFilterOk() (*bool, bool)`

GetMacFilterOk returns a tuple with the MacFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacFilter

`func (o *DHCPSettings) SetMacFilter(v bool)`

SetMacFilter sets MacFilter field to given value.

### HasMacFilter

`func (o *DHCPSettings) HasMacFilter() bool`

HasMacFilter returns a boolean if a field has been set.

### GetNextServer

`func (o *DHCPSettings) GetNextServer() string`

GetNextServer returns the NextServer field if non-nil, zero value otherwise.

### GetNextServerOk

`func (o *DHCPSettings) GetNextServerOk() (*string, bool)`

GetNextServerOk returns a tuple with the NextServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextServer

`func (o *DHCPSettings) SetNextServer(v string)`

SetNextServer sets NextServer field to given value.

### HasNextServer

`func (o *DHCPSettings) HasNextServer() bool`

HasNextServer returns a boolean if a field has been set.

### GetServerIdentifier

`func (o *DHCPSettings) GetServerIdentifier() string`

GetServerIdentifier returns the ServerIdentifier field if non-nil, zero value otherwise.

### GetServerIdentifierOk

`func (o *DHCPSettings) GetServerIdentifierOk() (*string, bool)`

GetServerIdentifierOk returns a tuple with the ServerIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIdentifier

`func (o *DHCPSettings) SetServerIdentifier(v string)`

SetServerIdentifier sets ServerIdentifier field to given value.

### HasServerIdentifier

`func (o *DHCPSettings) HasServerIdentifier() bool`

HasServerIdentifier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


