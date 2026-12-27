# DHCPLeaseView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | Pointer to **string** | Option 61, as hex. | [optional] 
**Duid** | Pointer to **string** | The DUID inside an RFC 4361 client identifier, as hex. | [optional] 
**ExpiresAt** | Pointer to **time.Time** |  | [optional] 
**Hostname** | Pointer to **string** |  | [optional] 
**Ip** | **string** |  | 
**Mac** | **string** |  | 
**State** | **string** |  | 

## Methods

### NewDHCPLeaseView

`func NewDHCPLeaseView(ip string, mac string, state string, ) *DHCPLeaseView`

NewDHCPLeaseView instantiates a new DHCPLeaseView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPLeaseViewWithDefaults

`func NewDHCPLeaseViewWithDefaults() *DHCPLeaseView`

NewDHCPLeaseViewWithDefaults instantiates a new DHCPLeaseView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *DHCPLeaseView) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *DHCPLeaseView) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *DHCPLeaseView) SetClientId(v string)`

SetClientId sets ClientId field to given value.

### HasClientId

`func (o *DHCPLeaseView) HasClientId() bool`

HasClientId returns a boolean if a field has been set.

### GetDuid

`func (o *DHCPLeaseView) GetDuid() string`

GetDuid returns the Duid field if non-nil, zero value otherwise.

### GetDuidOk

`func (o *DHCPLeaseView) GetDuidOk() (*string, bool)`

GetDuidOk returns a tuple with the Duid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuid

`func (o *DHCPLeaseView) SetDuid(v string)`

SetDuid sets Duid field to given value.

### HasDuid

`func (o *DHCPLeaseView) HasDuid() bool`

HasDuid returns a boolean if a field has been set.

### GetExpiresAt

`func (o *DHCPLeaseView) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *DHCPLeaseView) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *DHCPLeaseView) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *DHCPLeaseView) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetHostname

`func (o *DHCPLeaseView) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *DHCPLeaseView) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *DHCPLeaseView) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *DHCPLeaseView) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetIp

`func (o *DHCPLeaseView) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *DHCPLeaseView) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *DHCPLeaseView) SetIp(v string)`

SetIp sets Ip field to given value.


### GetMac

`func (o *DHCPLeaseView) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DHCPLeaseView) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DHCPLeaseView) SetMac(v string)`

SetMac sets Mac field to given value.


### GetState

`func (o *DHCPLeaseView) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *DHCPLeaseView) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *DHCPLeaseView) SetState(v string)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


