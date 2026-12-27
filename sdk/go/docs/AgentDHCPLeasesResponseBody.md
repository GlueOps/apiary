# AgentDHCPLeasesResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Dropped** | **int64** | Leases outside the blocks this network serves, malformed, or repeated. | 
**Kept** | **int64** |  | 

## Methods

### NewAgentDHCPLeasesResponseBody

`func NewAgentDHCPLeasesResponseBody(dropped int64, kept int64, ) *AgentDHCPLeasesResponseBody`

NewAgentDHCPLeasesResponseBody instantiates a new AgentDHCPLeasesResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentDHCPLeasesResponseBodyWithDefaults

`func NewAgentDHCPLeasesResponseBodyWithDefaults() *AgentDHCPLeasesResponseBody`

NewAgentDHCPLeasesResponseBodyWithDefaults instantiates a new AgentDHCPLeasesResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AgentDHCPLeasesResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AgentDHCPLeasesResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AgentDHCPLeasesResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AgentDHCPLeasesResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDropped

`func (o *AgentDHCPLeasesResponseBody) GetDropped() int64`

GetDropped returns the Dropped field if non-nil, zero value otherwise.

### GetDroppedOk

`func (o *AgentDHCPLeasesResponseBody) GetDroppedOk() (*int64, bool)`

GetDroppedOk returns a tuple with the Dropped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDropped

`func (o *AgentDHCPLeasesResponseBody) SetDropped(v int64)`

SetDropped sets Dropped field to given value.


### GetKept

`func (o *AgentDHCPLeasesResponseBody) GetKept() int64`

GetKept returns the Kept field if non-nil, zero value otherwise.

### GetKeptOk

`func (o *AgentDHCPLeasesResponseBody) GetKeptOk() (*int64, bool)`

GetKeptOk returns a tuple with the Kept field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKept

`func (o *AgentDHCPLeasesResponseBody) SetKept(v int64)`

SetKept sets Kept field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


