# MaintenanceRunCounts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Failed** | **int64** |  | 
**Pending** | **int64** |  | 
**Skipped** | **int64** |  | 
**Total** | **int64** |  | 
**Upgraded** | **int64** | Nodes whose turn finished: upgraded, or found nothing to upgrade. | 
**Upgrading** | **int64** |  | 

## Methods

### NewMaintenanceRunCounts

`func NewMaintenanceRunCounts(failed int64, pending int64, skipped int64, total int64, upgraded int64, upgrading int64, ) *MaintenanceRunCounts`

NewMaintenanceRunCounts instantiates a new MaintenanceRunCounts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMaintenanceRunCountsWithDefaults

`func NewMaintenanceRunCountsWithDefaults() *MaintenanceRunCounts`

NewMaintenanceRunCountsWithDefaults instantiates a new MaintenanceRunCounts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFailed

`func (o *MaintenanceRunCounts) GetFailed() int64`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *MaintenanceRunCounts) GetFailedOk() (*int64, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *MaintenanceRunCounts) SetFailed(v int64)`

SetFailed sets Failed field to given value.


### GetPending

`func (o *MaintenanceRunCounts) GetPending() int64`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *MaintenanceRunCounts) GetPendingOk() (*int64, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *MaintenanceRunCounts) SetPending(v int64)`

SetPending sets Pending field to given value.


### GetSkipped

`func (o *MaintenanceRunCounts) GetSkipped() int64`

GetSkipped returns the Skipped field if non-nil, zero value otherwise.

### GetSkippedOk

`func (o *MaintenanceRunCounts) GetSkippedOk() (*int64, bool)`

GetSkippedOk returns a tuple with the Skipped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipped

`func (o *MaintenanceRunCounts) SetSkipped(v int64)`

SetSkipped sets Skipped field to given value.


### GetTotal

`func (o *MaintenanceRunCounts) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *MaintenanceRunCounts) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *MaintenanceRunCounts) SetTotal(v int64)`

SetTotal sets Total field to given value.


### GetUpgraded

`func (o *MaintenanceRunCounts) GetUpgraded() int64`

GetUpgraded returns the Upgraded field if non-nil, zero value otherwise.

### GetUpgradedOk

`func (o *MaintenanceRunCounts) GetUpgradedOk() (*int64, bool)`

GetUpgradedOk returns a tuple with the Upgraded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgraded

`func (o *MaintenanceRunCounts) SetUpgraded(v int64)`

SetUpgraded sets Upgraded field to given value.


### GetUpgrading

`func (o *MaintenanceRunCounts) GetUpgrading() int64`

GetUpgrading returns the Upgrading field if non-nil, zero value otherwise.

### GetUpgradingOk

`func (o *MaintenanceRunCounts) GetUpgradingOk() (*int64, bool)`

GetUpgradingOk returns a tuple with the Upgrading field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgrading

`func (o *MaintenanceRunCounts) SetUpgrading(v int64)`

SetUpgrading sets Upgrading field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


