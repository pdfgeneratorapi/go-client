# \TemplateLibraryAPI

All URIs are relative to *https://us1.pdfgeneratorapi.com/api/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetTemplateLibrary**](TemplateLibraryAPI.md#GetTemplateLibrary) | **Get** /templates/library | Get template library
[**GetTemplateLibraryItem**](TemplateLibraryAPI.md#GetTemplateLibraryItem) | **Get** /templates/library/{publicId} | Open template from the library
[**GetTemplateLibraryItems**](TemplateLibraryAPI.md#GetTemplateLibraryItems) | **Get** /templates/library/items | Open several templates from the library



## GetTemplateLibrary

> GetTemplateLibrary200Response GetTemplateLibrary(ctx).Tags(tags).Execute()

Get template library



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/pdfgeneratorapi/go-client/v8"
)

func main() {
	tags := "tags_example" // string | Filter template by tags (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplateLibraryAPI.GetTemplateLibrary(context.Background()).Tags(tags).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplateLibraryAPI.GetTemplateLibrary``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateLibrary`: GetTemplateLibrary200Response
	fmt.Fprintf(os.Stdout, "Response from `TemplateLibraryAPI.GetTemplateLibrary`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateLibraryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **tags** | **string** | Filter template by tags | 

### Return type

[**GetTemplateLibrary200Response**](GetTemplateLibrary200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTemplateLibraryItem

> InlineObject18 GetTemplateLibraryItem(ctx, publicId).Images(images).Execute()

Open template from the library



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/pdfgeneratorapi/go-client/v8"
)

func main() {
	publicId := "bac8381bce1982e5f6957a0f52371336" // string | Resource public id
	images := "images_example" // string | `omit` replaces every file embedded in the definition with a short marker naming its type and size, such as `[omitted: image/png, 48 KB]`: an image given as a data URI (a component's `value`, a page's `backgroundImage`, an entry of `resources`) and the `backgroundPdf`. The rest of the definition is unchanged. A definition that still carries a marker cannot be saved: read the template with its images to change it, or change it with the template builder. `include`, the default, returns the definition whole.  (optional) (default to "include")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplateLibraryAPI.GetTemplateLibraryItem(context.Background(), publicId).Images(images).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplateLibraryAPI.GetTemplateLibraryItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateLibraryItem`: InlineObject18
	fmt.Fprintf(os.Stdout, "Response from `TemplateLibraryAPI.GetTemplateLibraryItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**publicId** | **string** | Resource public id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateLibraryItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **images** | **string** | &#x60;omit&#x60; replaces every file embedded in the definition with a short marker naming its type and size, such as &#x60;[omitted: image/png, 48 KB]&#x60;: an image given as a data URI (a component&#39;s &#x60;value&#x60;, a page&#39;s &#x60;backgroundImage&#x60;, an entry of &#x60;resources&#x60;) and the &#x60;backgroundPdf&#x60;. The rest of the definition is unchanged. A definition that still carries a marker cannot be saved: read the template with its images to change it, or change it with the template builder. &#x60;include&#x60;, the default, returns the definition whole.  | [default to &quot;include&quot;]

### Return type

[**InlineObject18**](InlineObject18.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTemplateLibraryItems

> GetTemplateLibraryItems200Response GetTemplateLibraryItems(ctx).Ids(ids).Images(images).Execute()

Open several templates from the library



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/pdfgeneratorapi/go-client/v8"
)

func main() {
	ids := []string{"Inner_example"} // []string | The `public_id`s of the library templates to open, comma separated, at most 5 and each once.
	images := "images_example" // string | `omit` replaces every file embedded in the definition with a short marker naming its type and size, such as `[omitted: image/png, 48 KB]`: an image given as a data URI (a component's `value`, a page's `backgroundImage`, an entry of `resources`) and the `backgroundPdf`. The rest of the definition is unchanged. A definition that still carries a marker cannot be saved: read the template with its images to change it, or change it with the template builder. `include`, the default, returns the definition whole.  (optional) (default to "include")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplateLibraryAPI.GetTemplateLibraryItems(context.Background()).Ids(ids).Images(images).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplateLibraryAPI.GetTemplateLibraryItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateLibraryItems`: GetTemplateLibraryItems200Response
	fmt.Fprintf(os.Stdout, "Response from `TemplateLibraryAPI.GetTemplateLibraryItems`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateLibraryItemsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ids** | **[]string** | The &#x60;public_id&#x60;s of the library templates to open, comma separated, at most 5 and each once. | 
 **images** | **string** | &#x60;omit&#x60; replaces every file embedded in the definition with a short marker naming its type and size, such as &#x60;[omitted: image/png, 48 KB]&#x60;: an image given as a data URI (a component&#39;s &#x60;value&#x60;, a page&#39;s &#x60;backgroundImage&#x60;, an entry of &#x60;resources&#x60;) and the &#x60;backgroundPdf&#x60;. The rest of the definition is unchanged. A definition that still carries a marker cannot be saved: read the template with its images to change it, or change it with the template builder. &#x60;include&#x60;, the default, returns the definition whole.  | [default to &quot;include&quot;]

### Return type

[**GetTemplateLibraryItems200Response**](GetTemplateLibraryItems200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

