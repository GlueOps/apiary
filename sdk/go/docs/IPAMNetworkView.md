# IPAMNetworkView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Blocks** | [**[]IPAMBlockView**](IPAMBlockView.md) |  | 
**Clusters** | [**[]IPAMClusterView**](IPAMClusterView.md) |  | 
**Description** | Pointer to **string** |  | [optional] 
**Dhcp** | Pointer to [**DHCPSettings**](DHCPSettings.md) | Absent when DHCP is off on this network. | [optional] 
**DhcpServers** | [**[]DHCPServerView**](DHCPServerView.md) |  | 
**Id** | **string** |  | 
**Isolated** | Pointer to **bool** | Nobody else is on this segment. Without this, DHCP pools and network boot need the MAC filter. | [optional] 
**LeasesReportedAt** | Pointer to **time.Time** | When the primary last reported its leases. Absent when it never has. | [optional] 
**MacPrefix** | Pointer to **string** | The three octets guest MACs start with. DHCP addresses generate theirs from it. | [optional] 
**Name** | **string** |  | 
**Usage** | [**IPAMUsage**](IPAMUsage.md) | Every block&#39;s, added up. | 
**Warnings** | **[]string** |  | 

## Methods

### NewIPAMNetworkView

`func NewIPAMNetworkView(blocks []IPAMBlockView, clusters []IPAMClusterView, dhcpServers []DHCPServerView, id string, name string, usage IPAMUsage, warnings []string, ) *IPAMNetworkView`

NewIPAMNetworkView instantiates a new IPAMNetworkView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMNetworkViewWithDefaults

`func NewIPAMNetworkViewWithDefaults() *IPAMNetworkView`

NewIPAMNetworkViewWithDefaults instantiates a new IPAMNetworkView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMNetworkView) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMNetworkView) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMNetworkView) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMNetworkView) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetBlocks

`func (o *IPAMNetworkView) GetBlocks() []IPAMBlockView`

GetBlocks returns the Blocks field if non-nil, zero value otherwise.

### GetBlocksOk

`func (o *IPAMNetworkView) GetBlocksOk() (*[]IPAMBlockView, bool)`

GetBlocksOk returns a tuple with the Blocks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocks

`func (o *IPAMNetworkView) SetBlocks(v []IPAMBlockView)`

SetBlocks sets Blocks field to given value.


### SetBlocksNil

`func (o *IPAMNetworkView) SetBlocksNil(b bool)`

 SetBlocksNil sets the value for Blocks to be an explicit nil

### UnsetBlocks
`func (o *IPAMNetworkView) UnsetBlocks()`

UnsetBlocks ensures that no value is present for Blocks, not even an explicit nil
### GetClusters

`func (o *IPAMNetworkView) GetClusters() []IPAMClusterView`

GetClusters returns the Clusters field if non-nil, zero value otherwise.

### GetClustersOk

`func (o *IPAMNetworkView) GetClustersOk() (*[]IPAMClusterView, bool)`

GetClustersOk returns a tuple with the Clusters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusters

`func (o *IPAMNetworkView) SetClusters(v []IPAMClusterView)`

SetClusters sets Clusters field to given value.


### SetClustersNil

`func (o *IPAMNetworkView) SetClustersNil(b bool)`

 SetClustersNil sets the value for Clusters to be an explicit nil

### UnsetClusters
`func (o *IPAMNetworkView) UnsetClusters()`

UnsetClusters ensures that no value is present for Clusters, not even an explicit nil
### GetDescription

`func (o *IPAMNetworkView) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IPAMNetworkView) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IPAMNetworkView) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IPAMNetworkView) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDhcp

`func (o *IPAMNetworkView) GetDhcp() DHCPSettings`

GetDhcp returns the Dhcp field if non-nil, zero value otherwise.

### GetDhcpOk

`func (o *IPAMNetworkView) GetDhcpOk() (*DHCPSettings, bool)`

GetDhcpOk returns a tuple with the Dhcp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcp

`func (o *IPAMNetworkView) SetDhcp(v DHCPSettings)`

SetDhcp sets Dhcp field to given value.

### HasDhcp

`func (o *IPAMNetworkView) HasDhcp() bool`

HasDhcp returns a boolean if a field has been set.

### GetDhcpServers

`func (o *IPAMNetworkView) GetDhcpServers() []DHCPServerView`

GetDhcpServers returns the DhcpServers field if non-nil, zero value otherwise.

### GetDhcpServersOk

`func (o *IPAMNetworkView) GetDhcpServersOk() (*[]DHCPServerView, bool)`

GetDhcpServersOk returns a tuple with the DhcpServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpServers

`func (o *IPAMNetworkView) SetDhcpServers(v []DHCPServerView)`

SetDhcpServers sets DhcpServers field to given value.


### SetDhcpServersNil

`func (o *IPAMNetworkView) SetDhcpServersNil(b bool)`

 SetDhcpServersNil sets the value for DhcpServers to be an explicit nil

### UnsetDhcpServers
`func (o *IPAMNetworkView) UnsetDhcpServers()`

UnsetDhcpServers ensures that no value is present for DhcpServers, not even an explicit nil
### GetId

`func (o *IPAMNetworkView) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IPAMNetworkView) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IPAMNetworkView) SetId(v string)`

SetId sets Id field to given value.


### GetIsolated

`func (o *IPAMNetworkView) GetIsolated() bool`

GetIsolated returns the Isolated field if non-nil, zero value otherwise.

### GetIsolatedOk

`func (o *IPAMNetworkView) GetIsolatedOk() (*bool, bool)`

GetIsolatedOk returns a tuple with the Isolated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsolated

`func (o *IPAMNetworkView) SetIsolated(v bool)`

SetIsolated sets Isolated field to given value.

### HasIsolated

`func (o *IPAMNetworkView) HasIsolated() bool`

HasIsolated returns a boolean if a field has been set.

### GetLeasesReportedAt

`func (o *IPAMNetworkView) GetLeasesReportedAt() time.Time`

GetLeasesReportedAt returns the LeasesReportedAt field if non-nil, zero value otherwise.

### GetLeasesReportedAtOk

`func (o *IPAMNetworkView) GetLeasesReportedAtOk() (*time.Time, bool)`

GetLeasesReportedAtOk returns a tuple with the LeasesReportedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeasesReportedAt

`func (o *IPAMNetworkView) SetLeasesReportedAt(v time.Time)`

SetLeasesReportedAt sets LeasesReportedAt field to given value.

### HasLeasesReportedAt

`func (o *IPAMNetworkView) HasLeasesReportedAt() bool`

HasLeasesReportedAt returns a boolean if a field has been set.

### GetMacPrefix

`func (o *IPAMNetworkView) GetMacPrefix() string`

GetMacPrefix returns the MacPrefix field if non-nil, zero value otherwise.

### GetMacPrefixOk

`func (o *IPAMNetworkView) GetMacPrefixOk() (*string, bool)`

GetMacPrefixOk returns a tuple with the MacPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacPrefix

`func (o *IPAMNetworkView) SetMacPrefix(v string)`

SetMacPrefix sets MacPrefix field to given value.

### HasMacPrefix

`func (o *IPAMNetworkView) HasMacPrefix() bool`

HasMacPrefix returns a boolean if a field has been set.

### GetName

`func (o *IPAMNetworkView) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IPAMNetworkView) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IPAMNetworkView) SetName(v string)`

SetName sets Name field to given value.


### GetUsage

`func (o *IPAMNetworkView) GetUsage() IPAMUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *IPAMNetworkView) GetUsageOk() (*IPAMUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *IPAMNetworkView) SetUsage(v IPAMUsage)`

SetUsage sets Usage field to given value.


### GetWarnings

`func (o *IPAMNetworkView) GetWarnings() []string`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *IPAMNetworkView) GetWarningsOk() (*[]string, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *IPAMNetworkView) SetWarnings(v []string)`

SetWarnings sets Warnings field to given value.


### SetWarningsNil

`func (o *IPAMNetworkView) SetWarningsNil(b bool)`

 SetWarningsNil sets the value for Warnings to be an explicit nil

### UnsetWarnings
`func (o *IPAMNetworkView) UnsetWarnings()`

UnsetWarnings ensures that no value is present for Warnings, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


