# AgentDHCPLeasesRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Leases** | [**[]DHCPLeaseLine**](DHCPLeaseLine.md) | Every current lease. Replaces what was reported before. | 

## Methods

### NewAgentDHCPLeasesRequestBody

`func NewAgentDHCPLeasesRequestBody(leases []DHCPLeaseLine, ) *AgentDHCPLeasesRequestBody`

NewAgentDHCPLeasesRequestBody instantiates a new AgentDHCPLeasesRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentDHCPLeasesRequestBodyWithDefaults

`func NewAgentDHCPLeasesRequestBodyWithDefaults() *AgentDHCPLeasesRequestBody`

NewAgentDHCPLeasesRequestBodyWithDefaults instantiates a new AgentDHCPLeasesRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AgentDHCPLeasesRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AgentDHCPLeasesRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AgentDHCPLeasesRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AgentDHCPLeasesRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetLeases

`func (o *AgentDHCPLeasesRequestBody) GetLeases() []DHCPLeaseLine`

GetLeases returns the Leases field if non-nil, zero value otherwise.

### GetLeasesOk

`func (o *AgentDHCPLeasesRequestBody) GetLeasesOk() (*[]DHCPLeaseLine, bool)`

GetLeasesOk returns a tuple with the Leases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeases

`func (o *AgentDHCPLeasesRequestBody) SetLeases(v []DHCPLeaseLine)`

SetLeases sets Leases field to given value.


### SetLeasesNil

`func (o *AgentDHCPLeasesRequestBody) SetLeasesNil(b bool)`

 SetLeasesNil sets the value for Leases to be an explicit nil

### UnsetLeases
`func (o *AgentDHCPLeasesRequestBody) UnsetLeases()`

UnsetLeases ensures that no value is present for Leases, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


