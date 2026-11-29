# MaintenanceMigrationView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Direction** | **string** |  | 
**From** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 
**Status** | **string** |  | 
**To** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** | qemu or lxc. | [optional] 
**Vmid** | **string** |  | 

## Methods

### NewMaintenanceMigrationView

`func NewMaintenanceMigrationView(direction string, status string, vmid string, ) *MaintenanceMigrationView`

NewMaintenanceMigrationView instantiates a new MaintenanceMigrationView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMaintenanceMigrationViewWithDefaults

`func NewMaintenanceMigrationViewWithDefaults() *MaintenanceMigrationView`

NewMaintenanceMigrationViewWithDefaults instantiates a new MaintenanceMigrationView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDirection

`func (o *MaintenanceMigrationView) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *MaintenanceMigrationView) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *MaintenanceMigrationView) SetDirection(v string)`

SetDirection sets Direction field to given value.


### GetFrom

`func (o *MaintenanceMigrationView) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *MaintenanceMigrationView) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *MaintenanceMigrationView) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *MaintenanceMigrationView) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetName

`func (o *MaintenanceMigrationView) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MaintenanceMigrationView) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MaintenanceMigrationView) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MaintenanceMigrationView) HasName() bool`

HasName returns a boolean if a field has been set.

### GetReason

`func (o *MaintenanceMigrationView) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *MaintenanceMigrationView) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *MaintenanceMigrationView) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *MaintenanceMigrationView) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetStatus

`func (o *MaintenanceMigrationView) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MaintenanceMigrationView) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MaintenanceMigrationView) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTo

`func (o *MaintenanceMigrationView) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *MaintenanceMigrationView) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *MaintenanceMigrationView) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *MaintenanceMigrationView) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetType

`func (o *MaintenanceMigrationView) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MaintenanceMigrationView) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MaintenanceMigrationView) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *MaintenanceMigrationView) HasType() bool`

HasType returns a boolean if a field has been set.

### GetVmid

`func (o *MaintenanceMigrationView) GetVmid() string`

GetVmid returns the Vmid field if non-nil, zero value otherwise.

### GetVmidOk

`func (o *MaintenanceMigrationView) GetVmidOk() (*string, bool)`

GetVmidOk returns a tuple with the Vmid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVmid

`func (o *MaintenanceMigrationView) SetVmid(v string)`

SetVmid sets Vmid field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


