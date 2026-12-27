# MaintenanceScheduleInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**DrainBwlimitMib** | Pointer to **int64** | Per-migration bandwidth limit in MiB/s; 0 is no limit. | [optional] 
**DrainMode** | Pointer to **string** | Move each node&#39;s guests off before upgrading it. off (the default): guests go down with the reboot. return-home: guests are live-migrated to other nodes and moved back once the node is upgraded. one-way: nodes are taken emptiest first and guests move only onto nodes this run has already upgraded, where they stay. A node with a guest that cannot be moved or placed fails before anything moves. Clusters only. | [optional] 
**DrainTargets** | Pointer to **[]string** | Hypervisor ids in this window&#39;s cluster that guests may move to. Empty means any other node in the cluster. | [optional] 
**DurationMinutes** | **int64** | How long the window stays open. A node already rebooting when it closes is allowed to finish; no new node starts. | 
**Enabled** | **bool** |  | 
**Kind** | **string** |  | 
**MaintenancePct** | Pointer to **int64** | Failure budget, as a percentage of the run&#39;s size: the run carries on past failed nodes, one at a time, until failures exceed it. 0 (the default) stops at the first failure. In a cluster, a run carries on past a failure only while the cluster keeps a vote to spare. | [optional] 
**MaxNodesPerRun** | Pointer to **int64** | The most nodes one run works; 0 (the default) is all of them. The rest are left for the next window, which starts with the least recently maintained. | [optional] 
**MigrationNetwork** | Pointer to **string** | CIDR for migration traffic, e.g. the cluster&#39;s private network; empty uses the cluster default. | [optional] 
**Name** | **string** |  | 
**OnceAt** | Pointer to **time.Time** | When a one-off window opens. A time in the past still opens the window now, provided the window has not already closed. | [optional] 
**Reboot** | **string** | Reboot policy each node&#39;s dist-upgrade runs with. | 
**StartTime** | Pointer to **string** | Local time the window opens, HH:MM 24-hour, in timezone. | [optional] 
**Timezone** | Pointer to **string** | IANA zone name. Required for a recurring window: 02:00 means 02:00 local in summer and in winter. | [optional] 
**Weekdays** | Pointer to **[]int64** | Days the window opens on, 0 &#x3D; Sunday … 6 &#x3D; Saturday, in timezone. | [optional] 

## Methods

### NewMaintenanceScheduleInput

`func NewMaintenanceScheduleInput(durationMinutes int64, enabled bool, kind string, name string, reboot string, ) *MaintenanceScheduleInput`

NewMaintenanceScheduleInput instantiates a new MaintenanceScheduleInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMaintenanceScheduleInputWithDefaults

`func NewMaintenanceScheduleInputWithDefaults() *MaintenanceScheduleInput`

NewMaintenanceScheduleInputWithDefaults instantiates a new MaintenanceScheduleInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *MaintenanceScheduleInput) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *MaintenanceScheduleInput) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *MaintenanceScheduleInput) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *MaintenanceScheduleInput) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDrainBwlimitMib

`func (o *MaintenanceScheduleInput) GetDrainBwlimitMib() int64`

GetDrainBwlimitMib returns the DrainBwlimitMib field if non-nil, zero value otherwise.

### GetDrainBwlimitMibOk

`func (o *MaintenanceScheduleInput) GetDrainBwlimitMibOk() (*int64, bool)`

GetDrainBwlimitMibOk returns a tuple with the DrainBwlimitMib field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainBwlimitMib

`func (o *MaintenanceScheduleInput) SetDrainBwlimitMib(v int64)`

SetDrainBwlimitMib sets DrainBwlimitMib field to given value.

### HasDrainBwlimitMib

`func (o *MaintenanceScheduleInput) HasDrainBwlimitMib() bool`

HasDrainBwlimitMib returns a boolean if a field has been set.

### GetDrainMode

`func (o *MaintenanceScheduleInput) GetDrainMode() string`

GetDrainMode returns the DrainMode field if non-nil, zero value otherwise.

### GetDrainModeOk

`func (o *MaintenanceScheduleInput) GetDrainModeOk() (*string, bool)`

GetDrainModeOk returns a tuple with the DrainMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainMode

`func (o *MaintenanceScheduleInput) SetDrainMode(v string)`

SetDrainMode sets DrainMode field to given value.

### HasDrainMode

`func (o *MaintenanceScheduleInput) HasDrainMode() bool`

HasDrainMode returns a boolean if a field has been set.

### GetDrainTargets

`func (o *MaintenanceScheduleInput) GetDrainTargets() []string`

GetDrainTargets returns the DrainTargets field if non-nil, zero value otherwise.

### GetDrainTargetsOk

`func (o *MaintenanceScheduleInput) GetDrainTargetsOk() (*[]string, bool)`

GetDrainTargetsOk returns a tuple with the DrainTargets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainTargets

`func (o *MaintenanceScheduleInput) SetDrainTargets(v []string)`

SetDrainTargets sets DrainTargets field to given value.

### HasDrainTargets

`func (o *MaintenanceScheduleInput) HasDrainTargets() bool`

HasDrainTargets returns a boolean if a field has been set.

### SetDrainTargetsNil

`func (o *MaintenanceScheduleInput) SetDrainTargetsNil(b bool)`

 SetDrainTargetsNil sets the value for DrainTargets to be an explicit nil

### UnsetDrainTargets
`func (o *MaintenanceScheduleInput) UnsetDrainTargets()`

UnsetDrainTargets ensures that no value is present for DrainTargets, not even an explicit nil
### GetDurationMinutes

`func (o *MaintenanceScheduleInput) GetDurationMinutes() int64`

GetDurationMinutes returns the DurationMinutes field if non-nil, zero value otherwise.

### GetDurationMinutesOk

`func (o *MaintenanceScheduleInput) GetDurationMinutesOk() (*int64, bool)`

GetDurationMinutesOk returns a tuple with the DurationMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMinutes

`func (o *MaintenanceScheduleInput) SetDurationMinutes(v int64)`

SetDurationMinutes sets DurationMinutes field to given value.


### GetEnabled

`func (o *MaintenanceScheduleInput) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *MaintenanceScheduleInput) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *MaintenanceScheduleInput) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetKind

`func (o *MaintenanceScheduleInput) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *MaintenanceScheduleInput) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *MaintenanceScheduleInput) SetKind(v string)`

SetKind sets Kind field to given value.


### GetMaintenancePct

`func (o *MaintenanceScheduleInput) GetMaintenancePct() int64`

GetMaintenancePct returns the MaintenancePct field if non-nil, zero value otherwise.

### GetMaintenancePctOk

`func (o *MaintenanceScheduleInput) GetMaintenancePctOk() (*int64, bool)`

GetMaintenancePctOk returns a tuple with the MaintenancePct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaintenancePct

`func (o *MaintenanceScheduleInput) SetMaintenancePct(v int64)`

SetMaintenancePct sets MaintenancePct field to given value.

### HasMaintenancePct

`func (o *MaintenanceScheduleInput) HasMaintenancePct() bool`

HasMaintenancePct returns a boolean if a field has been set.

### GetMaxNodesPerRun

`func (o *MaintenanceScheduleInput) GetMaxNodesPerRun() int64`

GetMaxNodesPerRun returns the MaxNodesPerRun field if non-nil, zero value otherwise.

### GetMaxNodesPerRunOk

`func (o *MaintenanceScheduleInput) GetMaxNodesPerRunOk() (*int64, bool)`

GetMaxNodesPerRunOk returns a tuple with the MaxNodesPerRun field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxNodesPerRun

`func (o *MaintenanceScheduleInput) SetMaxNodesPerRun(v int64)`

SetMaxNodesPerRun sets MaxNodesPerRun field to given value.

### HasMaxNodesPerRun

`func (o *MaintenanceScheduleInput) HasMaxNodesPerRun() bool`

HasMaxNodesPerRun returns a boolean if a field has been set.

### GetMigrationNetwork

`func (o *MaintenanceScheduleInput) GetMigrationNetwork() string`

GetMigrationNetwork returns the MigrationNetwork field if non-nil, zero value otherwise.

### GetMigrationNetworkOk

`func (o *MaintenanceScheduleInput) GetMigrationNetworkOk() (*string, bool)`

GetMigrationNetworkOk returns a tuple with the MigrationNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMigrationNetwork

`func (o *MaintenanceScheduleInput) SetMigrationNetwork(v string)`

SetMigrationNetwork sets MigrationNetwork field to given value.

### HasMigrationNetwork

`func (o *MaintenanceScheduleInput) HasMigrationNetwork() bool`

HasMigrationNetwork returns a boolean if a field has been set.

### GetName

`func (o *MaintenanceScheduleInput) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MaintenanceScheduleInput) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MaintenanceScheduleInput) SetName(v string)`

SetName sets Name field to given value.


### GetOnceAt

`func (o *MaintenanceScheduleInput) GetOnceAt() time.Time`

GetOnceAt returns the OnceAt field if non-nil, zero value otherwise.

### GetOnceAtOk

`func (o *MaintenanceScheduleInput) GetOnceAtOk() (*time.Time, bool)`

GetOnceAtOk returns a tuple with the OnceAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnceAt

`func (o *MaintenanceScheduleInput) SetOnceAt(v time.Time)`

SetOnceAt sets OnceAt field to given value.

### HasOnceAt

`func (o *MaintenanceScheduleInput) HasOnceAt() bool`

HasOnceAt returns a boolean if a field has been set.

### GetReboot

`func (o *MaintenanceScheduleInput) GetReboot() string`

GetReboot returns the Reboot field if non-nil, zero value otherwise.

### GetRebootOk

`func (o *MaintenanceScheduleInput) GetRebootOk() (*string, bool)`

GetRebootOk returns a tuple with the Reboot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReboot

`func (o *MaintenanceScheduleInput) SetReboot(v string)`

SetReboot sets Reboot field to given value.


### GetStartTime

`func (o *MaintenanceScheduleInput) GetStartTime() string`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *MaintenanceScheduleInput) GetStartTimeOk() (*string, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *MaintenanceScheduleInput) SetStartTime(v string)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *MaintenanceScheduleInput) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetTimezone

`func (o *MaintenanceScheduleInput) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *MaintenanceScheduleInput) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *MaintenanceScheduleInput) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *MaintenanceScheduleInput) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetWeekdays

`func (o *MaintenanceScheduleInput) GetWeekdays() []int64`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *MaintenanceScheduleInput) GetWeekdaysOk() (*[]int64, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *MaintenanceScheduleInput) SetWeekdays(v []int64)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *MaintenanceScheduleInput) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### SetWeekdaysNil

`func (o *MaintenanceScheduleInput) SetWeekdaysNil(b bool)`

 SetWeekdaysNil sets the value for Weekdays to be an explicit nil

### UnsetWeekdays
`func (o *MaintenanceScheduleInput) UnsetWeekdays()`

UnsetWeekdays ensures that no value is present for Weekdays, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


