# IPAMSetClustersRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**ClusterIds** | **[]string** |  | 

## Methods

### NewIPAMSetClustersRequestBody

`func NewIPAMSetClustersRequestBody(clusterIds []string, ) *IPAMSetClustersRequestBody`

NewIPAMSetClustersRequestBody instantiates a new IPAMSetClustersRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIPAMSetClustersRequestBodyWithDefaults

`func NewIPAMSetClustersRequestBodyWithDefaults() *IPAMSetClustersRequestBody`

NewIPAMSetClustersRequestBodyWithDefaults instantiates a new IPAMSetClustersRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *IPAMSetClustersRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *IPAMSetClustersRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *IPAMSetClustersRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *IPAMSetClustersRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetClusterIds

`func (o *IPAMSetClustersRequestBody) GetClusterIds() []string`

GetClusterIds returns the ClusterIds field if non-nil, zero value otherwise.

### GetClusterIdsOk

`func (o *IPAMSetClustersRequestBody) GetClusterIdsOk() (*[]string, bool)`

GetClusterIdsOk returns a tuple with the ClusterIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterIds

`func (o *IPAMSetClustersRequestBody) SetClusterIds(v []string)`

SetClusterIds sets ClusterIds field to given value.


### SetClusterIdsNil

`func (o *IPAMSetClustersRequestBody) SetClusterIdsNil(b bool)`

 SetClusterIdsNil sets the value for ClusterIds to be an explicit nil

### UnsetClusterIds
`func (o *IPAMSetClustersRequestBody) UnsetClusterIds()`

UnsetClusterIds ensures that no value is present for ClusterIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


