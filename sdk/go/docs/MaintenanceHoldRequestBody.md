# MaintenanceHoldRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Reason** | **string** | Why this host is excluded, e.g. &#39;carries the edge firewalls&#39;. Shown on every run that skips it. | 

## Methods

### NewMaintenanceHoldRequestBody

`func NewMaintenanceHoldRequestBody(reason string, ) *MaintenanceHoldRequestBody`

NewMaintenanceHoldRequestBody instantiates a new MaintenanceHoldRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMaintenanceHoldRequestBodyWithDefaults

`func NewMaintenanceHoldRequestBodyWithDefaults() *MaintenanceHoldRequestBody`

NewMaintenanceHoldRequestBodyWithDefaults instantiates a new MaintenanceHoldRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *MaintenanceHoldRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *MaintenanceHoldRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *MaintenanceHoldRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *MaintenanceHoldRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetReason

`func (o *MaintenanceHoldRequestBody) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *MaintenanceHoldRequestBody) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *MaintenanceHoldRequestBody) SetReason(v string)`

SetReason sets Reason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


