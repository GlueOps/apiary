# DHCPLeaseLine

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | Pointer to **string** | Option 61, as hex. Colon-separated octets are accepted. | [optional] 
**ExpiresAt** | Pointer to **time.Time** |  | [optional] 
**Hostname** | Pointer to **string** | What the client called itself. Untrusted: sanitised again on arrival. | [optional] 
**Ip** | **string** |  | 
**Mac** | **string** |  | 
**State** | **string** |  | 

## Methods

### NewDHCPLeaseLine

`func NewDHCPLeaseLine(ip string, mac string, state string, ) *DHCPLeaseLine`

NewDHCPLeaseLine instantiates a new DHCPLeaseLine object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPLeaseLineWithDefaults

`func NewDHCPLeaseLineWithDefaults() *DHCPLeaseLine`

NewDHCPLeaseLineWithDefaults instantiates a new DHCPLeaseLine object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *DHCPLeaseLine) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *DHCPLeaseLine) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *DHCPLeaseLine) SetClientId(v string)`

SetClientId sets ClientId field to given value.

### HasClientId

`func (o *DHCPLeaseLine) HasClientId() bool`

HasClientId returns a boolean if a field has been set.

### GetExpiresAt

`func (o *DHCPLeaseLine) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *DHCPLeaseLine) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *DHCPLeaseLine) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *DHCPLeaseLine) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetHostname

`func (o *DHCPLeaseLine) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *DHCPLeaseLine) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *DHCPLeaseLine) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *DHCPLeaseLine) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetIp

`func (o *DHCPLeaseLine) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *DHCPLeaseLine) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *DHCPLeaseLine) SetIp(v string)`

SetIp sets Ip field to given value.


### GetMac

`func (o *DHCPLeaseLine) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DHCPLeaseLine) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DHCPLeaseLine) SetMac(v string)`

SetMac sets Mac field to given value.


### GetState

`func (o *DHCPLeaseLine) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *DHCPLeaseLine) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *DHCPLeaseLine) SetState(v string)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


