# ManagementAddressRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Address** | **string** | An IP address or host name the control plane can reach this machine&#39;s SSH on. Empty clears the override. | 

## Methods

### NewManagementAddressRequestBody

`func NewManagementAddressRequestBody(address string, ) *ManagementAddressRequestBody`

NewManagementAddressRequestBody instantiates a new ManagementAddressRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewManagementAddressRequestBodyWithDefaults

`func NewManagementAddressRequestBodyWithDefaults() *ManagementAddressRequestBody`

NewManagementAddressRequestBodyWithDefaults instantiates a new ManagementAddressRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *ManagementAddressRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *ManagementAddressRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *ManagementAddressRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *ManagementAddressRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAddress

`func (o *ManagementAddressRequestBody) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *ManagementAddressRequestBody) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *ManagementAddressRequestBody) SetAddress(v string)`

SetAddress sets Address field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


