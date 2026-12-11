# ValidatePdfSignaturesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileUrl** | **string** | Public HTTPS URL to a PDF document, up to 20 MB | 
**FileBase64** | **string** | PDF document in base64 encoded string format, up to 20 MB | 

## Methods

### NewValidatePdfSignaturesRequest

`func NewValidatePdfSignaturesRequest(fileUrl string, fileBase64 string, ) *ValidatePdfSignaturesRequest`

NewValidatePdfSignaturesRequest instantiates a new ValidatePdfSignaturesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewValidatePdfSignaturesRequestWithDefaults

`func NewValidatePdfSignaturesRequestWithDefaults() *ValidatePdfSignaturesRequest`

NewValidatePdfSignaturesRequestWithDefaults instantiates a new ValidatePdfSignaturesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileUrl

`func (o *ValidatePdfSignaturesRequest) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *ValidatePdfSignaturesRequest) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *ValidatePdfSignaturesRequest) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.


### GetFileBase64

`func (o *ValidatePdfSignaturesRequest) GetFileBase64() string`

GetFileBase64 returns the FileBase64 field if non-nil, zero value otherwise.

### GetFileBase64Ok

`func (o *ValidatePdfSignaturesRequest) GetFileBase64Ok() (*string, bool)`

GetFileBase64Ok returns a tuple with the FileBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileBase64

`func (o *ValidatePdfSignaturesRequest) SetFileBase64(v string)`

SetFileBase64 sets FileBase64 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


