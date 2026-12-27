# DHCPDesiredHA

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PeerAddress** | **string** |  | 
**PeerCert** | **string** | The partner&#39;s certificate, PEM: the only one this server&#39;s HA listener accepts. | 
**PeerName** | **string** |  | 
**PeerRole** | **string** |  | 
**Port** | **int64** |  | 
**ThisAddress** | **string** | Where this server&#39;s HA listener listens. Must be on this host. | 
**ThisCertSha256** | **string** | Fingerprint of this server&#39;s own certificate as the partner pins it. Reload when it changes. | 
**ThisName** | **string** | This server&#39;s name in the pair. | 
**ThisRole** | **string** |  | 

## Methods

### NewDHCPDesiredHA

`func NewDHCPDesiredHA(peerAddress string, peerCert string, peerName string, peerRole string, port int64, thisAddress string, thisCertSha256 string, thisName string, thisRole string, ) *DHCPDesiredHA`

NewDHCPDesiredHA instantiates a new DHCPDesiredHA object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPDesiredHAWithDefaults

`func NewDHCPDesiredHAWithDefaults() *DHCPDesiredHA`

NewDHCPDesiredHAWithDefaults instantiates a new DHCPDesiredHA object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPeerAddress

`func (o *DHCPDesiredHA) GetPeerAddress() string`

GetPeerAddress returns the PeerAddress field if non-nil, zero value otherwise.

### GetPeerAddressOk

`func (o *DHCPDesiredHA) GetPeerAddressOk() (*string, bool)`

GetPeerAddressOk returns a tuple with the PeerAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeerAddress

`func (o *DHCPDesiredHA) SetPeerAddress(v string)`

SetPeerAddress sets PeerAddress field to given value.


### GetPeerCert

`func (o *DHCPDesiredHA) GetPeerCert() string`

GetPeerCert returns the PeerCert field if non-nil, zero value otherwise.

### GetPeerCertOk

`func (o *DHCPDesiredHA) GetPeerCertOk() (*string, bool)`

GetPeerCertOk returns a tuple with the PeerCert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeerCert

`func (o *DHCPDesiredHA) SetPeerCert(v string)`

SetPeerCert sets PeerCert field to given value.


### GetPeerName

`func (o *DHCPDesiredHA) GetPeerName() string`

GetPeerName returns the PeerName field if non-nil, zero value otherwise.

### GetPeerNameOk

`func (o *DHCPDesiredHA) GetPeerNameOk() (*string, bool)`

GetPeerNameOk returns a tuple with the PeerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeerName

`func (o *DHCPDesiredHA) SetPeerName(v string)`

SetPeerName sets PeerName field to given value.


### GetPeerRole

`func (o *DHCPDesiredHA) GetPeerRole() string`

GetPeerRole returns the PeerRole field if non-nil, zero value otherwise.

### GetPeerRoleOk

`func (o *DHCPDesiredHA) GetPeerRoleOk() (*string, bool)`

GetPeerRoleOk returns a tuple with the PeerRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeerRole

`func (o *DHCPDesiredHA) SetPeerRole(v string)`

SetPeerRole sets PeerRole field to given value.


### GetPort

`func (o *DHCPDesiredHA) GetPort() int64`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *DHCPDesiredHA) GetPortOk() (*int64, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *DHCPDesiredHA) SetPort(v int64)`

SetPort sets Port field to given value.


### GetThisAddress

`func (o *DHCPDesiredHA) GetThisAddress() string`

GetThisAddress returns the ThisAddress field if non-nil, zero value otherwise.

### GetThisAddressOk

`func (o *DHCPDesiredHA) GetThisAddressOk() (*string, bool)`

GetThisAddressOk returns a tuple with the ThisAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThisAddress

`func (o *DHCPDesiredHA) SetThisAddress(v string)`

SetThisAddress sets ThisAddress field to given value.


### GetThisCertSha256

`func (o *DHCPDesiredHA) GetThisCertSha256() string`

GetThisCertSha256 returns the ThisCertSha256 field if non-nil, zero value otherwise.

### GetThisCertSha256Ok

`func (o *DHCPDesiredHA) GetThisCertSha256Ok() (*string, bool)`

GetThisCertSha256Ok returns a tuple with the ThisCertSha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThisCertSha256

`func (o *DHCPDesiredHA) SetThisCertSha256(v string)`

SetThisCertSha256 sets ThisCertSha256 field to given value.


### GetThisName

`func (o *DHCPDesiredHA) GetThisName() string`

GetThisName returns the ThisName field if non-nil, zero value otherwise.

### GetThisNameOk

`func (o *DHCPDesiredHA) GetThisNameOk() (*string, bool)`

GetThisNameOk returns a tuple with the ThisName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThisName

`func (o *DHCPDesiredHA) SetThisName(v string)`

SetThisName sets ThisName field to given value.


### GetThisRole

`func (o *DHCPDesiredHA) GetThisRole() string`

GetThisRole returns the ThisRole field if non-nil, zero value otherwise.

### GetThisRoleOk

`func (o *DHCPDesiredHA) GetThisRoleOk() (*string, bool)`

GetThisRoleOk returns a tuple with the ThisRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThisRole

`func (o *DHCPDesiredHA) SetThisRole(v string)`

SetThisRole sets ThisRole field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


