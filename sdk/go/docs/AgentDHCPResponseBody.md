# AgentDHCPResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Desired** | Pointer to [**DHCPDesired**](DHCPDesired.md) | What to serve. Present for a primary, and for a standby once its pair is ready. | [optional] 
**Digest** | Pointer to **string** |  | [optional] 
**Role** | **string** |  | 

## Methods

### NewAgentDHCPResponseBody

`func NewAgentDHCPResponseBody(role string, ) *AgentDHCPResponseBody`

NewAgentDHCPResponseBody instantiates a new AgentDHCPResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentDHCPResponseBodyWithDefaults

`func NewAgentDHCPResponseBodyWithDefaults() *AgentDHCPResponseBody`

NewAgentDHCPResponseBodyWithDefaults instantiates a new AgentDHCPResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AgentDHCPResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AgentDHCPResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AgentDHCPResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AgentDHCPResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDesired

`func (o *AgentDHCPResponseBody) GetDesired() DHCPDesired`

GetDesired returns the Desired field if non-nil, zero value otherwise.

### GetDesiredOk

`func (o *AgentDHCPResponseBody) GetDesiredOk() (*DHCPDesired, bool)`

GetDesiredOk returns a tuple with the Desired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesired

`func (o *AgentDHCPResponseBody) SetDesired(v DHCPDesired)`

SetDesired sets Desired field to given value.

### HasDesired

`func (o *AgentDHCPResponseBody) HasDesired() bool`

HasDesired returns a boolean if a field has been set.

### GetDigest

`func (o *AgentDHCPResponseBody) GetDigest() string`

GetDigest returns the Digest field if non-nil, zero value otherwise.

### GetDigestOk

`func (o *AgentDHCPResponseBody) GetDigestOk() (*string, bool)`

GetDigestOk returns a tuple with the Digest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigest

`func (o *AgentDHCPResponseBody) SetDigest(v string)`

SetDigest sets Digest field to given value.

### HasDigest

`func (o *AgentDHCPResponseBody) HasDigest() bool`

HasDigest returns a boolean if a field has been set.

### GetRole

`func (o *AgentDHCPResponseBody) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *AgentDHCPResponseBody) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *AgentDHCPResponseBody) SetRole(v string)`

SetRole sets Role field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


