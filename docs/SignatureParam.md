# SignatureParam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ImageUrl** | **string** | Public HTTPS URL to a PNG image, up to 2 MB | 
**Location** | [**SignatureLocationParam**](SignatureLocationParam.md) |  | 
**ImageBase64** | **string** | PNG image in base64 encoded string format, up to 2 MB | 

## Methods

### NewSignatureParam

`func NewSignatureParam(imageUrl string, location SignatureLocationParam, imageBase64 string, ) *SignatureParam`

NewSignatureParam instantiates a new SignatureParam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignatureParamWithDefaults

`func NewSignatureParamWithDefaults() *SignatureParam`

NewSignatureParamWithDefaults instantiates a new SignatureParam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImageUrl

`func (o *SignatureParam) GetImageUrl() string`

GetImageUrl returns the ImageUrl field if non-nil, zero value otherwise.

### GetImageUrlOk

`func (o *SignatureParam) GetImageUrlOk() (*string, bool)`

GetImageUrlOk returns a tuple with the ImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageUrl

`func (o *SignatureParam) SetImageUrl(v string)`

SetImageUrl sets ImageUrl field to given value.


### GetLocation

`func (o *SignatureParam) GetLocation() SignatureLocationParam`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SignatureParam) GetLocationOk() (*SignatureLocationParam, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SignatureParam) SetLocation(v SignatureLocationParam)`

SetLocation sets Location field to given value.


### GetImageBase64

`func (o *SignatureParam) GetImageBase64() string`

GetImageBase64 returns the ImageBase64 field if non-nil, zero value otherwise.

### GetImageBase64Ok

`func (o *SignatureParam) GetImageBase64Ok() (*string, bool)`

GetImageBase64Ok returns a tuple with the ImageBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageBase64

`func (o *SignatureParam) SetImageBase64(v string)`

SetImageBase64 sets ImageBase64 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


