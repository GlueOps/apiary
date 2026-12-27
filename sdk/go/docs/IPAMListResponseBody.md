# IPAMListResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**LeaseOptions** | **[]int64** | The DHCP lease times on offer, in seconds. | 
**Networks** | [**[]IPAMNetworkView**](IPAMNetworkView.md) |  | 

## Methods

### NewIPAMListResponseBody

`func NewIPAMListResponseBody(leaseOptions []int64, networks []IPAMNetworkView, ) *IPAMListResponseBody`

NewIPAMListResponseBody instantiates a new IPAMListResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMListResponseBodyWithDefaults

`func NewIPAMListResponseBodyWithDefaults() *IPAMListResponseBody`

NewIPAMListResponseBodyWithDefaults instantiates a new IPAMListResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMListResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMListResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMListResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMListResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetLeaseOptions

`func (o *IPAMListResponseBody) GetLeaseOptions() []int64`

GetLeaseOptions returns the LeaseOptions field if non-nil, zero value otherwise.

### GetLeaseOptionsOk

`func (o *IPAMListResponseBody) GetLeaseOptionsOk() (*[]int64, bool)`

GetLeaseOptionsOk returns a tuple with the LeaseOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeaseOptions

`func (o *IPAMListResponseBody) SetLeaseOptions(v []int64)`

SetLeaseOptions sets LeaseOptions field to given value.


### SetLeaseOptionsNil

`func (o *IPAMListResponseBody) SetLeaseOptionsNil(b bool)`

 SetLeaseOptionsNil sets the value for LeaseOptions to be an explicit nil

### UnsetLeaseOptions
`func (o *IPAMListResponseBody) UnsetLeaseOptions()`

UnsetLeaseOptions ensures that no value is present for LeaseOptions, not even an explicit nil
### GetNetworks

`func (o *IPAMListResponseBody) GetNetworks() []IPAMNetworkView`

GetNetworks returns the Networks field if non-nil, zero value otherwise.

### GetNetworksOk

`func (o *IPAMListResponseBody) GetNetworksOk() (*[]IPAMNetworkView, bool)`

GetNetworksOk returns a tuple with the Networks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworks

`func (o *IPAMListResponseBody) SetNetworks(v []IPAMNetworkView)`

SetNetworks sets Networks field to given value.


### SetNetworksNil

`func (o *IPAMListResponseBody) SetNetworksNil(b bool)`

 SetNetworksNil sets the value for Networks to be an explicit nil

### UnsetNetworks
`func (o *IPAMListResponseBody) UnsetNetworks()`

UnsetNetworks ensures that no value is present for Networks, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


