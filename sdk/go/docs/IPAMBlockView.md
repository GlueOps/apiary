# IPAMBlockView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Addresses** | [**[]IPAMAddressView**](IPAMAddressView.md) |  | 
**Cidr** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**Dhcp** | Pointer to [**DHCPSubnetView**](DHCPSubnetView.md) | How DHCP serves this block. Absent when it does not. | [optional] 
**Gateway** | **string** |  | 
**Id** | **string** |  | 
**Leases** | [**[]DHCPLeaseView**](DHCPLeaseView.md) | What the primary DHCP server last reported. See the network&#39;s leases_reported_at for how recent. | 
**Usage** | [**IPAMUsage**](IPAMUsage.md) |  | 

## Methods

### NewIPAMBlockView

`func NewIPAMBlockView(addresses []IPAMAddressView, cidr string, gateway string, id string, leases []DHCPLeaseView, usage IPAMUsage, ) *IPAMBlockView`

NewIPAMBlockView instantiates a new IPAMBlockView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMBlockViewWithDefaults

`func NewIPAMBlockViewWithDefaults() *IPAMBlockView`

NewIPAMBlockViewWithDefaults instantiates a new IPAMBlockView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddresses

`func (o *IPAMBlockView) GetAddresses() []IPAMAddressView`

GetAddresses returns the Addresses field if non-nil, zero value otherwise.

### GetAddressesOk

`func (o *IPAMBlockView) GetAddressesOk() (*[]IPAMAddressView, bool)`

GetAddressesOk returns a tuple with the Addresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddresses

`func (o *IPAMBlockView) SetAddresses(v []IPAMAddressView)`

SetAddresses sets Addresses field to given value.


### SetAddressesNil

`func (o *IPAMBlockView) SetAddressesNil(b bool)`

 SetAddressesNil sets the value for Addresses to be an explicit nil

### UnsetAddresses
`func (o *IPAMBlockView) UnsetAddresses()`

UnsetAddresses ensures that no value is present for Addresses, not even an explicit nil
### GetCidr

`func (o *IPAMBlockView) GetCidr() string`

GetCidr returns the Cidr field if non-nil, zero value otherwise.

### GetCidrOk

`func (o *IPAMBlockView) GetCidrOk() (*string, bool)`

GetCidrOk returns a tuple with the Cidr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCidr

`func (o *IPAMBlockView) SetCidr(v string)`

SetCidr sets Cidr field to given value.


### GetDescription

`func (o *IPAMBlockView) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IPAMBlockView) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IPAMBlockView) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IPAMBlockView) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDhcp

`func (o *IPAMBlockView) GetDhcp() DHCPSubnetView`

GetDhcp returns the Dhcp field if non-nil, zero value otherwise.

### GetDhcpOk

`func (o *IPAMBlockView) GetDhcpOk() (*DHCPSubnetView, bool)`

GetDhcpOk returns a tuple with the Dhcp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcp

`func (o *IPAMBlockView) SetDhcp(v DHCPSubnetView)`

SetDhcp sets Dhcp field to given value.

### HasDhcp

`func (o *IPAMBlockView) HasDhcp() bool`

HasDhcp returns a boolean if a field has been set.

### GetGateway

`func (o *IPAMBlockView) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *IPAMBlockView) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *IPAMBlockView) SetGateway(v string)`

SetGateway sets Gateway field to given value.


### GetId

`func (o *IPAMBlockView) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IPAMBlockView) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IPAMBlockView) SetId(v string)`

SetId sets Id field to given value.


### GetLeases

`func (o *IPAMBlockView) GetLeases() []DHCPLeaseView`

GetLeases returns the Leases field if non-nil, zero value otherwise.

### GetLeasesOk

`func (o *IPAMBlockView) GetLeasesOk() (*[]DHCPLeaseView, bool)`

GetLeasesOk returns a tuple with the Leases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeases

`func (o *IPAMBlockView) SetLeases(v []DHCPLeaseView)`

SetLeases sets Leases field to given value.


### SetLeasesNil

`func (o *IPAMBlockView) SetLeasesNil(b bool)`

 SetLeasesNil sets the value for Leases to be an explicit nil

### UnsetLeases
`func (o *IPAMBlockView) UnsetLeases()`

UnsetLeases ensures that no value is present for Leases, not even an explicit nil
### GetUsage

`func (o *IPAMBlockView) GetUsage() IPAMUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *IPAMBlockView) GetUsageOk() (*IPAMUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *IPAMBlockView) SetUsage(v IPAMUsage)`

SetUsage sets Usage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


