# DHCPSetServersRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Servers** | [**[]DHCPServerBody**](DHCPServerBody.md) | None, one primary, or a primary and a standby. | 

## Methods

### NewDHCPSetServersRequestBody

`func NewDHCPSetServersRequestBody(servers []DHCPServerBody, ) *DHCPSetServersRequestBody`

NewDHCPSetServersRequestBody instantiates a new DHCPSetServersRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDHCPSetServersRequestBodyWithDefaults

`func NewDHCPSetServersRequestBodyWithDefaults() *DHCPSetServersRequestBody`

NewDHCPSetServersRequestBodyWithDefaults instantiates a new DHCPSetServersRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *DHCPSetServersRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *DHCPSetServersRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *DHCPSetServersRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *DHCPSetServersRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetServers

`func (o *DHCPSetServersRequestBody) GetServers() []DHCPServerBody`

GetServers returns the Servers field if non-nil, zero value otherwise.

### GetServersOk

`func (o *DHCPSetServersRequestBody) GetServersOk() (*[]DHCPServerBody, bool)`

GetServersOk returns a tuple with the Servers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServers

`func (o *DHCPSetServersRequestBody) SetServers(v []DHCPServerBody)`

SetServers sets Servers field to given value.


### SetServersNil

`func (o *DHCPSetServersRequestBody) SetServersNil(b bool)`

 SetServersNil sets the value for Servers to be an explicit nil

### UnsetServers
`func (o *DHCPSetServersRequestBody) UnsetServers()`

UnsetServers ensures that no value is present for Servers, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


