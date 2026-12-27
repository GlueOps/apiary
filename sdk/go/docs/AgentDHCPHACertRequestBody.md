# AgentDHCPHACertRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Cert** | **string** | This host&#39;s HA certificate, PEM. The certificate alone: a request carrying anything else, a key above all, is refused. | 

## Methods

### NewAgentDHCPHACertRequestBody

`func NewAgentDHCPHACertRequestBody(cert string, ) *AgentDHCPHACertRequestBody`

NewAgentDHCPHACertRequestBody instantiates a new AgentDHCPHACertRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentDHCPHACertRequestBodyWithDefaults

`func NewAgentDHCPHACertRequestBodyWithDefaults() *AgentDHCPHACertRequestBody`

NewAgentDHCPHACertRequestBodyWithDefaults instantiates a new AgentDHCPHACertRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AgentDHCPHACertRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AgentDHCPHACertRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AgentDHCPHACertRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AgentDHCPHACertRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetCert

`func (o *AgentDHCPHACertRequestBody) GetCert() string`

GetCert returns the Cert field if non-nil, zero value otherwise.

### GetCertOk

`func (o *AgentDHCPHACertRequestBody) GetCertOk() (*string, bool)`

GetCertOk returns a tuple with the Cert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCert

`func (o *AgentDHCPHACertRequestBody) SetCert(v string)`

SetCert sets Cert field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


