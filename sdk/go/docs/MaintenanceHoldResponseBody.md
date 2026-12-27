# MaintenanceHoldResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**HeldAt** | Pointer to **time.Time** | Absent once released. | [optional] 
**HypervisorId** | **string** |  | 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewMaintenanceHoldResponseBody

`func NewMaintenanceHoldResponseBody(hypervisorId string, ) *MaintenanceHoldResponseBody`

NewMaintenanceHoldResponseBody instantiates a new MaintenanceHoldResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMaintenanceHoldResponseBodyWithDefaults

`func NewMaintenanceHoldResponseBodyWithDefaults() *MaintenanceHoldResponseBody`

NewMaintenanceHoldResponseBodyWithDefaults instantiates a new MaintenanceHoldResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *MaintenanceHoldResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *MaintenanceHoldResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *MaintenanceHoldResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *MaintenanceHoldResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetHeldAt

`func (o *MaintenanceHoldResponseBody) GetHeldAt() time.Time`

GetHeldAt returns the HeldAt field if non-nil, zero value otherwise.

### GetHeldAtOk

`func (o *MaintenanceHoldResponseBody) GetHeldAtOk() (*time.Time, bool)`

GetHeldAtOk returns a tuple with the HeldAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeldAt

`func (o *MaintenanceHoldResponseBody) SetHeldAt(v time.Time)`

SetHeldAt sets HeldAt field to given value.

### HasHeldAt

`func (o *MaintenanceHoldResponseBody) HasHeldAt() bool`

HasHeldAt returns a boolean if a field has been set.

### GetHypervisorId

`func (o *MaintenanceHoldResponseBody) GetHypervisorId() string`

GetHypervisorId returns the HypervisorId field if non-nil, zero value otherwise.

### GetHypervisorIdOk

`func (o *MaintenanceHoldResponseBody) GetHypervisorIdOk() (*string, bool)`

GetHypervisorIdOk returns a tuple with the HypervisorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHypervisorId

`func (o *MaintenanceHoldResponseBody) SetHypervisorId(v string)`

SetHypervisorId sets HypervisorId field to given value.


### GetReason

`func (o *MaintenanceHoldResponseBody) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *MaintenanceHoldResponseBody) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *MaintenanceHoldResponseBody) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *MaintenanceHoldResponseBody) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


