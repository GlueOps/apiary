# \IPAMAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**IpamAddressesCreate**](IPAMAPI.md#IpamAddressesCreate) | **Post** /api/v1/ipam/blocks/{id}/addresses | Record addresses
[**IpamAddressesDelete**](IPAMAPI.md#IpamAddressesDelete) | **Delete** /api/v1/ipam/addresses/{id} | Free an address
[**IpamAddressesUpdate**](IPAMAPI.md#IpamAddressesUpdate) | **Put** /api/v1/ipam/addresses/{id} | Change what an address is used for
[**IpamBlocksCreate**](IPAMAPI.md#IpamBlocksCreate) | **Post** /api/v1/ipam/networks/{id}/blocks | Add a public block to a network
[**IpamBlocksDelete**](IPAMAPI.md#IpamBlocksDelete) | **Delete** /api/v1/ipam/blocks/{id} | Remove a block from a network
[**IpamBlocksUpdate**](IPAMAPI.md#IpamBlocksUpdate) | **Put** /api/v1/ipam/blocks/{id} | Change a block&#39;s gateway and description
[**IpamNetworksCreate**](IPAMAPI.md#IpamNetworksCreate) | **Post** /api/v1/ipam/networks | Create an IP network
[**IpamNetworksDelete**](IPAMAPI.md#IpamNetworksDelete) | **Delete** /api/v1/ipam/networks/{id} | Delete an IP network
[**IpamNetworksList**](IPAMAPI.md#IpamNetworksList) | **Get** /api/v1/ipam/networks | List IP networks
[**IpamNetworksSetClusters**](IPAMAPI.md#IpamNetworksSetClusters) | **Put** /api/v1/ipam/networks/{id}/clusters | Set which clusters are on a network
[**IpamNetworksUpdate**](IPAMAPI.md#IpamNetworksUpdate) | **Put** /api/v1/ipam/networks/{id} | Change an IP network&#39;s settings



## IpamAddressesCreate

> IPAMNetworkView IpamAddressesCreate(ctx, id).IPAMAddAddressesRequestBody(iPAMAddAddressesRequestBody).Execute()

Record addresses



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMAddAddressesRequestBody := *openapiclient.NewIPAMAddAddressesRequestBody("First_example", "Kind_example") // IPAMAddAddressesRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamAddressesCreate(context.Background(), id).IPAMAddAddressesRequestBody(iPAMAddAddressesRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamAddressesCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamAddressesCreate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamAddressesCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamAddressesCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMAddAddressesRequestBody** | [**IPAMAddAddressesRequestBody**](IPAMAddAddressesRequestBody.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamAddressesDelete

> IPAMNetworkView IpamAddressesDelete(ctx, id).Execute()

Free an address



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamAddressesDelete(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamAddressesDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamAddressesDelete`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamAddressesDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamAddressesDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamAddressesUpdate

> IPAMNetworkView IpamAddressesUpdate(ctx, id).IPAMUpdateAddressRequestBody(iPAMUpdateAddressRequestBody).Execute()

Change what an address is used for

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMUpdateAddressRequestBody := *openapiclient.NewIPAMUpdateAddressRequestBody("Kind_example") // IPAMUpdateAddressRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamAddressesUpdate(context.Background(), id).IPAMUpdateAddressRequestBody(iPAMUpdateAddressRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamAddressesUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamAddressesUpdate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamAddressesUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamAddressesUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMUpdateAddressRequestBody** | [**IPAMUpdateAddressRequestBody**](IPAMUpdateAddressRequestBody.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamBlocksCreate

> IPAMNetworkView IpamBlocksCreate(ctx, id).IPAMAddBlockRequestBody(iPAMAddBlockRequestBody).Execute()

Add a public block to a network



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMAddBlockRequestBody := *openapiclient.NewIPAMAddBlockRequestBody("Cidr_example", "Gateway_example") // IPAMAddBlockRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamBlocksCreate(context.Background(), id).IPAMAddBlockRequestBody(iPAMAddBlockRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamBlocksCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamBlocksCreate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamBlocksCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamBlocksCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMAddBlockRequestBody** | [**IPAMAddBlockRequestBody**](IPAMAddBlockRequestBody.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamBlocksDelete

> IPAMNetworkView IpamBlocksDelete(ctx, id).Execute()

Remove a block from a network



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamBlocksDelete(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamBlocksDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamBlocksDelete`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamBlocksDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamBlocksDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamBlocksUpdate

> IPAMNetworkView IpamBlocksUpdate(ctx, id).IPAMBlockSettings(iPAMBlockSettings).Execute()

Change a block's gateway and description



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMBlockSettings := *openapiclient.NewIPAMBlockSettings("Gateway_example") // IPAMBlockSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamBlocksUpdate(context.Background(), id).IPAMBlockSettings(iPAMBlockSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamBlocksUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamBlocksUpdate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamBlocksUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamBlocksUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMBlockSettings** | [**IPAMBlockSettings**](IPAMBlockSettings.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamNetworksCreate

> IPAMNetworkView IpamNetworksCreate(ctx).IPAMNetworkSettings(iPAMNetworkSettings).Execute()

Create an IP network

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	iPAMNetworkSettings := *openapiclient.NewIPAMNetworkSettings("Name_example") // IPAMNetworkSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamNetworksCreate(context.Background()).IPAMNetworkSettings(iPAMNetworkSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamNetworksCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamNetworksCreate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamNetworksCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiIpamNetworksCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **iPAMNetworkSettings** | [**IPAMNetworkSettings**](IPAMNetworkSettings.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamNetworksDelete

> IpamNetworksDelete(ctx, id).Execute()

Delete an IP network



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.IPAMAPI.IpamNetworksDelete(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamNetworksDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamNetworksDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamNetworksList

> IPAMListResponseBody IpamNetworksList(ctx).Execute()

List IP networks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamNetworksList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamNetworksList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamNetworksList`: IPAMListResponseBody
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamNetworksList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiIpamNetworksListRequest struct via the builder pattern


### Return type

[**IPAMListResponseBody**](IPAMListResponseBody.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamNetworksSetClusters

> IPAMNetworkView IpamNetworksSetClusters(ctx, id).IPAMSetClustersRequestBody(iPAMSetClustersRequestBody).Execute()

Set which clusters are on a network



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMSetClustersRequestBody := *openapiclient.NewIPAMSetClustersRequestBody([]string{"ClusterIds_example"}) // IPAMSetClustersRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamNetworksSetClusters(context.Background(), id).IPAMSetClustersRequestBody(iPAMSetClustersRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamNetworksSetClusters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamNetworksSetClusters`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamNetworksSetClusters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamNetworksSetClustersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMSetClustersRequestBody** | [**IPAMSetClustersRequestBody**](IPAMSetClustersRequestBody.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## IpamNetworksUpdate

> IPAMNetworkView IpamNetworksUpdate(ctx, id).IPAMNetworkSettings(iPAMNetworkSettings).Execute()

Change an IP network's settings



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/glueops/apiary/sdk/go/apiary"
)

func main() {
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	iPAMNetworkSettings := *openapiclient.NewIPAMNetworkSettings("Name_example") // IPAMNetworkSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAMAPI.IpamNetworksUpdate(context.Background(), id).IPAMNetworkSettings(iPAMNetworkSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAMAPI.IpamNetworksUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `IpamNetworksUpdate`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `IPAMAPI.IpamNetworksUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiIpamNetworksUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **iPAMNetworkSettings** | [**IPAMNetworkSettings**](IPAMNetworkSettings.md) |  | 

### Return type

[**IPAMNetworkView**](IPAMNetworkView.md)

### Authorization

[OrgKeySecret](../README.md#OrgKeySecret), [OrgKeyAuth](../README.md#OrgKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

