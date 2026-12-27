# GetVersionResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**Commit** | **string** | Short commit the server was built from, or none. | 
**Date** | **string** | Build time, UTC, or unknown. | 
**Version** | **string** | Release tag, or dev-&lt;short commit&gt; for a source build, or dev. | 

## Methods

### NewGetVersionResponseBody

`func NewGetVersionResponseBody(commit string, date string, version string, ) *GetVersionResponseBody`

NewGetVersionResponseBody instantiates a new GetVersionResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetVersionResponseBodyWithDefaults

`func NewGetVersionResponseBodyWithDefaults() *GetVersionResponseBody`

NewGetVersionResponseBodyWithDefaults instantiates a new GetVersionResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *GetVersionResponseBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *GetVersionResponseBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *GetVersionResponseBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *GetVersionResponseBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetCommit

`func (o *GetVersionResponseBody) GetCommit() string`

GetCommit returns the Commit field if non-nil, zero value otherwise.

### GetCommitOk

`func (o *GetVersionResponseBody) GetCommitOk() (*string, bool)`

GetCommitOk returns a tuple with the Commit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommit

`func (o *GetVersionResponseBody) SetCommit(v string)`

SetCommit sets Commit field to given value.


### GetDate

`func (o *GetVersionResponseBody) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *GetVersionResponseBody) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *GetVersionResponseBody) SetDate(v string)`

SetDate sets Date field to given value.


### GetVersion

`func (o *GetVersionResponseBody) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetVersionResponseBody) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetVersionResponseBody) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


