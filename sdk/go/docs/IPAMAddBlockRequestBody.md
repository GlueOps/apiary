# IPAMAddBlockRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Cidr** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**Gateway** | **string** |  | 

## Methods

### NewIPAMAddBlockRequestBody

`func NewIPAMAddBlockRequestBody(cidr string, gateway string, ) *IPAMAddBlockRequestBody`

NewIPAMAddBlockRequestBody instantiates a new IPAMAddBlockRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMAddBlockRequestBodyWithDefaults

`func NewIPAMAddBlockRequestBodyWithDefaults() *IPAMAddBlockRequestBody`

NewIPAMAddBlockRequestBodyWithDefaults instantiates a new IPAMAddBlockRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMAddBlockRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMAddBlockRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMAddBlockRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMAddBlockRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetCidr

`func (o *IPAMAddBlockRequestBody) GetCidr() string`

GetCidr returns the Cidr field if non-nil, zero value otherwise.

### GetCidrOk

`func (o *IPAMAddBlockRequestBody) GetCidrOk() (*string, bool)`

GetCidrOk returns a tuple with the Cidr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCidr

`func (o *IPAMAddBlockRequestBody) SetCidr(v string)`

SetCidr sets Cidr field to given value.


### GetDescription

`func (o *IPAMAddBlockRequestBody) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IPAMAddBlockRequestBody) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IPAMAddBlockRequestBody) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IPAMAddBlockRequestBody) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetGateway

`func (o *IPAMAddBlockRequestBody) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *IPAMAddBlockRequestBody) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *IPAMAddBlockRequestBody) SetGateway(v string)`

SetGateway sets Gateway field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


