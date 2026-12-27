# AgentDHCPHACertResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Sha256** | **string** | Fingerprint of the certificate as stored. | 

## Methods

### NewAgentDHCPHACertResponseBody

`func NewAgentDHCPHACertResponseBody(sha256 string, ) *AgentDHCPHACertResponseBody`

NewAgentDHCPHACertResponseBody instantiates a new AgentDHCPHACertResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentDHCPHACertResponseBodyWithDefaults

`func NewAgentDHCPHACertResponseBodyWithDefaults() *AgentDHCPHACertResponseBody`

NewAgentDHCPHACertResponseBodyWithDefaults instantiates a new AgentDHCPHACertResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AgentDHCPHACertResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AgentDHCPHACertResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AgentDHCPHACertResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AgentDHCPHACertResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetSha256

`func (o *AgentDHCPHACertResponseBody) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *AgentDHCPHACertResponseBody) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *AgentDHCPHACertResponseBody) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


