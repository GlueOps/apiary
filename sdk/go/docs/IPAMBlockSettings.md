# IPAMBlockSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Description** | Pointer to **string** |  | [optional] 
**Gateway** | **string** |  | 

## Methods

### NewIPAMBlockSettings

`func NewIPAMBlockSettings(gateway string, ) *IPAMBlockSettings`

NewIPAMBlockSettings instantiates a new IPAMBlockSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMBlockSettingsWithDefaults

`func NewIPAMBlockSettingsWithDefaults() *IPAMBlockSettings`

NewIPAMBlockSettingsWithDefaults instantiates a new IPAMBlockSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMBlockSettings) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMBlockSettings) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMBlockSettings) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMBlockSettings) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDescription

`func (o *IPAMBlockSettings) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IPAMBlockSettings) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IPAMBlockSettings) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IPAMBlockSettings) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetGateway

`func (o *IPAMBlockSettings) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *IPAMBlockSettings) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *IPAMBlockSettings) SetGateway(v string)`

SetGateway sets Gateway field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


