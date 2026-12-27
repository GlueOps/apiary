# CreateMaintenanceScheduleRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**DrainBwlimitMib** | Pointer to **int64** | Per-migration bandwidth limit in MiB/s; 0 is no limit. | [optional] 
**DrainMode** | Pointer to **string** | Move each node&#39;s guests off before upgrading it. off (the default): guests go down with the reboot. return-home: guests are live-migrated to other nodes and moved back once the node is upgraded. one-way: nodes are taken emptiest first and guests move only onto nodes this run has already upgraded, where they stay. A node with a guest that cannot be moved or placed fails before anything moves. Clusters only. | [optional] 
**DrainTargets** | Pointer to **[]string** | Hypervisor ids in this window&#39;s cluster that guests may move to. Empty means any other node in the cluster. | [optional] 
**DurationMinutes** | **int64** | How long the window stays open. A node already rebooting when it closes is allowed to finish; no new node starts. | 
**Enabled** | **bool** |  | 
**HiveId** | Pointer to **string** | The cluster this window maintains. | [optional] 
**Kind** | **string** |  | 
**MaintenancePct** | Pointer to **int64** | Failure budget, as a percentage of the run&#39;s size: the run carries on past failed nodes, one at a time, until failures exceed it. 0 (the default) stops at the first failure. In a cluster, a run carries on past a failure only while the cluster keeps a vote to spare. | [optional] 
**MaxNodesPerRun** | Pointer to **int64** | The most nodes one run works; 0 (the default) is all of them. The rest are left for the next window, which starts with the least recently maintained. | [optional] 
**MigrationNetwork** | Pointer to **string** | CIDR for migration traffic, e.g. the cluster&#39;s private network; empty uses the cluster default. | [optional] 
**Name** | **string** |  | 
**OnceAt** | Pointer to **time.Time** | When a one-off window opens. A time in the past still opens the window now, provided the window has not already closed. | [optional] 
**Reboot** | **string** | Reboot policy each node&#39;s dist-upgrade runs with. | 
**Standalone** | Pointer to **bool** | True maintains the standalone pool instead: every hypervisor in no cluster, resolved when each run starts. | [optional] 
**StartTime** | Pointer to **string** | Local time the window opens, HH:MM 24-hour, in timezone. | [optional] 
**Timezone** | Pointer to **string** | IANA zone name. Required for a recurring window: 02:00 means 02:00 local in summer and in winter. | [optional] 
**Weekdays** | Pointer to **[]int64** | Days the window opens on, 0 &#x3D; Sunday … 6 &#x3D; Saturday, in timezone. | [optional] 

## Methods

### NewCreateMaintenanceScheduleRequestBody

`func NewCreateMaintenanceScheduleRequestBody(durationMinutes int64, enabled bool, kind string, name string, reboot string, ) *CreateMaintenanceScheduleRequestBody`

NewCreateMaintenanceScheduleRequestBody instantiates a new CreateMaintenanceScheduleRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMaintenanceScheduleRequestBodyWithDefaults

`func NewCreateMaintenanceScheduleRequestBodyWithDefaults() *CreateMaintenanceScheduleRequestBody`

NewCreateMaintenanceScheduleRequestBodyWithDefaults instantiates a new CreateMaintenanceScheduleRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *CreateMaintenanceScheduleRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *CreateMaintenanceScheduleRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *CreateMaintenanceScheduleRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *CreateMaintenanceScheduleRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetDrainBwlimitMib

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainBwlimitMib() int64`

GetDrainBwlimitMib returns the DrainBwlimitMib field if non-nil, zero value otherwise.

### GetDrainBwlimitMibOk

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainBwlimitMibOk() (*int64, bool)`

GetDrainBwlimitMibOk returns a tuple with the DrainBwlimitMib field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainBwlimitMib

`func (o *CreateMaintenanceScheduleRequestBody) SetDrainBwlimitMib(v int64)`

SetDrainBwlimitMib sets DrainBwlimitMib field to given value.

### HasDrainBwlimitMib

`func (o *CreateMaintenanceScheduleRequestBody) HasDrainBwlimitMib() bool`

HasDrainBwlimitMib returns a boolean if a field has been set.

### GetDrainMode

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainMode() string`

GetDrainMode returns the DrainMode field if non-nil, zero value otherwise.

### GetDrainModeOk

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainModeOk() (*string, bool)`

GetDrainModeOk returns a tuple with the DrainMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainMode

`func (o *CreateMaintenanceScheduleRequestBody) SetDrainMode(v string)`

SetDrainMode sets DrainMode field to given value.

### HasDrainMode

`func (o *CreateMaintenanceScheduleRequestBody) HasDrainMode() bool`

HasDrainMode returns a boolean if a field has been set.

### GetDrainTargets

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainTargets() []string`

GetDrainTargets returns the DrainTargets field if non-nil, zero value otherwise.

### GetDrainTargetsOk

`func (o *CreateMaintenanceScheduleRequestBody) GetDrainTargetsOk() (*[]string, bool)`

GetDrainTargetsOk returns a tuple with the DrainTargets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDrainTargets

`func (o *CreateMaintenanceScheduleRequestBody) SetDrainTargets(v []string)`

SetDrainTargets sets DrainTargets field to given value.

### HasDrainTargets

`func (o *CreateMaintenanceScheduleRequestBody) HasDrainTargets() bool`

HasDrainTargets returns a boolean if a field has been set.

### SetDrainTargetsNil

`func (o *CreateMaintenanceScheduleRequestBody) SetDrainTargetsNil(b bool)`

 SetDrainTargetsNil sets the value for DrainTargets to be an explicit nil

### UnsetDrainTargets
`func (o *CreateMaintenanceScheduleRequestBody) UnsetDrainTargets()`

UnsetDrainTargets ensures that no value is present for DrainTargets, not even an explicit nil
### GetDurationMinutes

`func (o *CreateMaintenanceScheduleRequestBody) GetDurationMinutes() int64`

GetDurationMinutes returns the DurationMinutes field if non-nil, zero value otherwise.

### GetDurationMinutesOk

`func (o *CreateMaintenanceScheduleRequestBody) GetDurationMinutesOk() (*int64, bool)`

GetDurationMinutesOk returns a tuple with the DurationMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMinutes

`func (o *CreateMaintenanceScheduleRequestBody) SetDurationMinutes(v int64)`

SetDurationMinutes sets DurationMinutes field to given value.


### GetEnabled

`func (o *CreateMaintenanceScheduleRequestBody) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CreateMaintenanceScheduleRequestBody) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CreateMaintenanceScheduleRequestBody) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetHiveId

`func (o *CreateMaintenanceScheduleRequestBody) GetHiveId() string`

GetHiveId returns the HiveId field if non-nil, zero value otherwise.

### GetHiveIdOk

`func (o *CreateMaintenanceScheduleRequestBody) GetHiveIdOk() (*string, bool)`

GetHiveIdOk returns a tuple with the HiveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHiveId

`func (o *CreateMaintenanceScheduleRequestBody) SetHiveId(v string)`

SetHiveId sets HiveId field to given value.

### HasHiveId

`func (o *CreateMaintenanceScheduleRequestBody) HasHiveId() bool`

HasHiveId returns a boolean if a field has been set.

### GetKind

`func (o *CreateMaintenanceScheduleRequestBody) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *CreateMaintenanceScheduleRequestBody) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *CreateMaintenanceScheduleRequestBody) SetKind(v string)`

SetKind sets Kind field to given value.


### GetMaintenancePct

`func (o *CreateMaintenanceScheduleRequestBody) GetMaintenancePct() int64`

GetMaintenancePct returns the MaintenancePct field if non-nil, zero value otherwise.

### GetMaintenancePctOk

`func (o *CreateMaintenanceScheduleRequestBody) GetMaintenancePctOk() (*int64, bool)`

GetMaintenancePctOk returns a tuple with the MaintenancePct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaintenancePct

`func (o *CreateMaintenanceScheduleRequestBody) SetMaintenancePct(v int64)`

SetMaintenancePct sets MaintenancePct field to given value.

### HasMaintenancePct

`func (o *CreateMaintenanceScheduleRequestBody) HasMaintenancePct() bool`

HasMaintenancePct returns a boolean if a field has been set.

### GetMaxNodesPerRun

`func (o *CreateMaintenanceScheduleRequestBody) GetMaxNodesPerRun() int64`

GetMaxNodesPerRun returns the MaxNodesPerRun field if non-nil, zero value otherwise.

### GetMaxNodesPerRunOk

`func (o *CreateMaintenanceScheduleRequestBody) GetMaxNodesPerRunOk() (*int64, bool)`

GetMaxNodesPerRunOk returns a tuple with the MaxNodesPerRun field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxNodesPerRun

`func (o *CreateMaintenanceScheduleRequestBody) SetMaxNodesPerRun(v int64)`

SetMaxNodesPerRun sets MaxNodesPerRun field to given value.

### HasMaxNodesPerRun

`func (o *CreateMaintenanceScheduleRequestBody) HasMaxNodesPerRun() bool`

HasMaxNodesPerRun returns a boolean if a field has been set.

### GetMigrationNetwork

`func (o *CreateMaintenanceScheduleRequestBody) GetMigrationNetwork() string`

GetMigrationNetwork returns the MigrationNetwork field if non-nil, zero value otherwise.

### GetMigrationNetworkOk

`func (o *CreateMaintenanceScheduleRequestBody) GetMigrationNetworkOk() (*string, bool)`

GetMigrationNetworkOk returns a tuple with the MigrationNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMigrationNetwork

`func (o *CreateMaintenanceScheduleRequestBody) SetMigrationNetwork(v string)`

SetMigrationNetwork sets MigrationNetwork field to given value.

### HasMigrationNetwork

`func (o *CreateMaintenanceScheduleRequestBody) HasMigrationNetwork() bool`

HasMigrationNetwork returns a boolean if a field has been set.

### GetName

`func (o *CreateMaintenanceScheduleRequestBody) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateMaintenanceScheduleRequestBody) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateMaintenanceScheduleRequestBody) SetName(v string)`

SetName sets Name field to given value.


### GetOnceAt

`func (o *CreateMaintenanceScheduleRequestBody) GetOnceAt() time.Time`

GetOnceAt returns the OnceAt field if non-nil, zero value otherwise.

### GetOnceAtOk

`func (o *CreateMaintenanceScheduleRequestBody) GetOnceAtOk() (*time.Time, bool)`

GetOnceAtOk returns a tuple with the OnceAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnceAt

`func (o *CreateMaintenanceScheduleRequestBody) SetOnceAt(v time.Time)`

SetOnceAt sets OnceAt field to given value.

### HasOnceAt

`func (o *CreateMaintenanceScheduleRequestBody) HasOnceAt() bool`

HasOnceAt returns a boolean if a field has been set.

### GetReboot

`func (o *CreateMaintenanceScheduleRequestBody) GetReboot() string`

GetReboot returns the Reboot field if non-nil, zero value otherwise.

### GetRebootOk

`func (o *CreateMaintenanceScheduleRequestBody) GetRebootOk() (*string, bool)`

GetRebootOk returns a tuple with the Reboot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReboot

`func (o *CreateMaintenanceScheduleRequestBody) SetReboot(v string)`

SetReboot sets Reboot field to given value.


### GetStandalone

`func (o *CreateMaintenanceScheduleRequestBody) GetStandalone() bool`

GetStandalone returns the Standalone field if non-nil, zero value otherwise.

### GetStandaloneOk

`func (o *CreateMaintenanceScheduleRequestBody) GetStandaloneOk() (*bool, bool)`

GetStandaloneOk returns a tuple with the Standalone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandalone

`func (o *CreateMaintenanceScheduleRequestBody) SetStandalone(v bool)`

SetStandalone sets Standalone field to given value.

### HasStandalone

`func (o *CreateMaintenanceScheduleRequestBody) HasStandalone() bool`

HasStandalone returns a boolean if a field has been set.

### GetStartTime

`func (o *CreateMaintenanceScheduleRequestBody) GetStartTime() string`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *CreateMaintenanceScheduleRequestBody) GetStartTimeOk() (*string, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *CreateMaintenanceScheduleRequestBody) SetStartTime(v string)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *CreateMaintenanceScheduleRequestBody) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetTimezone

`func (o *CreateMaintenanceScheduleRequestBody) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *CreateMaintenanceScheduleRequestBody) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *CreateMaintenanceScheduleRequestBody) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *CreateMaintenanceScheduleRequestBody) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetWeekdays

`func (o *CreateMaintenanceScheduleRequestBody) GetWeekdays() []int64`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *CreateMaintenanceScheduleRequestBody) GetWeekdaysOk() (*[]int64, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *CreateMaintenanceScheduleRequestBody) SetWeekdays(v []int64)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *CreateMaintenanceScheduleRequestBody) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### SetWeekdaysNil

`func (o *CreateMaintenanceScheduleRequestBody) SetWeekdaysNil(b bool)`

 SetWeekdaysNil sets the value for Weekdays to be an explicit nil

### UnsetWeekdays
`func (o *CreateMaintenanceScheduleRequestBody) UnsetWeekdays()`

UnsetWeekdays ensures that no value is present for Weekdays, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


