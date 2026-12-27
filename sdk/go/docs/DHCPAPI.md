# \DHCPAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DhcpDisable**](DHCPAPI.md#DhcpDisable) | **Delete** /api/v1/dhcp/networks/{id} | Turn DHCP off for a network
[**DhcpServeBlock**](DHCPAPI.md#DhcpServeBlock) | **Put** /api/v1/dhcp/blocks/{id} | Serve a block with DHCP, or change how
[**DhcpSet**](DHCPAPI.md#DhcpSet) | **Put** /api/v1/dhcp/networks/{id} | Turn DHCP on for a network, or change its settings
[**DhcpSetServers**](DHCPAPI.md#DhcpSetServers) | **Put** /api/v1/dhcp/networks/{id}/servers | Set which hypervisors run DHCP
[**DhcpStopServingBlock**](DHCPAPI.md#DhcpStopServingBlock) | **Delete** /api/v1/dhcp/blocks/{id} | Stop serving a block with DHCP



## DhcpDisable

> IPAMNetworkView DhcpDisable(ctx, id).Execute()

Turn DHCP off for a network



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
	resp, r, err := apiClient.DHCPAPI.DhcpDisable(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DHCPAPI.DhcpDisable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DhcpDisable`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `DHCPAPI.DhcpDisable`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDhcpDisableRequest struct via the builder pattern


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


## DhcpServeBlock

> IPAMNetworkView DhcpServeBlock(ctx, id).DHCPSubnetSettings(dHCPSubnetSettings).Execute()

Serve a block with DHCP, or change how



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
	dHCPSubnetSettings := *openapiclient.NewDHCPSubnetSettings([]string{"DnsServers_example"}) // DHCPSubnetSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DHCPAPI.DhcpServeBlock(context.Background(), id).DHCPSubnetSettings(dHCPSubnetSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DHCPAPI.DhcpServeBlock``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DhcpServeBlock`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `DHCPAPI.DhcpServeBlock`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDhcpServeBlockRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dHCPSubnetSettings** | [**DHCPSubnetSettings**](DHCPSubnetSettings.md) |  | 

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


## DhcpSet

> IPAMNetworkView DhcpSet(ctx, id).DHCPSettings(dHCPSettings).Execute()

Turn DHCP on for a network, or change its settings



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
	dHCPSettings := *openapiclient.NewDHCPSettings() // DHCPSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DHCPAPI.DhcpSet(context.Background(), id).DHCPSettings(dHCPSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DHCPAPI.DhcpSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DhcpSet`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `DHCPAPI.DhcpSet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDhcpSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dHCPSettings** | [**DHCPSettings**](DHCPSettings.md) |  | 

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


## DhcpSetServers

> IPAMNetworkView DhcpSetServers(ctx, id).DHCPSetServersRequestBody(dHCPSetServersRequestBody).Execute()

Set which hypervisors run DHCP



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
	dHCPSetServersRequestBody := *openapiclient.NewDHCPSetServersRequestBody([]openapiclient.DHCPServerBody{*openapiclient.NewDHCPServerBody("HypervisorId_example", "Role_example")}) // DHCPSetServersRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DHCPAPI.DhcpSetServers(context.Background(), id).DHCPSetServersRequestBody(dHCPSetServersRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DHCPAPI.DhcpSetServers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DhcpSetServers`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `DHCPAPI.DhcpSetServers`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDhcpSetServersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **dHCPSetServersRequestBody** | [**DHCPSetServersRequestBody**](DHCPSetServersRequestBody.md) |  | 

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


## DhcpStopServingBlock

> IPAMNetworkView DhcpStopServingBlock(ctx, id).Execute()

Stop serving a block with DHCP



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
	resp, r, err := apiClient.DHCPAPI.DhcpStopServingBlock(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DHCPAPI.DhcpStopServingBlock``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DhcpStopServingBlock`: IPAMNetworkView
	fmt.Fprintf(os.Stdout, "Response from `DHCPAPI.DhcpStopServingBlock`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDhcpStopServingBlockRequest struct via the builder pattern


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

