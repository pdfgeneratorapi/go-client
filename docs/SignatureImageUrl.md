# SignatureImageUrl

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ImageUrl** | **string** | Public HTTPS URL to a PNG image, up to 2 MB | 
**Location** | [**SignatureLocationParam**](SignatureLocationParam.md) |  | 

## Methods

### NewSignatureImageUrl

`func NewSignatureImageUrl(imageUrl string, location SignatureLocationParam, ) *SignatureImageUrl`

NewSignatureImageUrl instantiates a new SignatureImageUrl object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignatureImageUrlWithDefaults

`func NewSignatureImageUrlWithDefaults() *SignatureImageUrl`

NewSignatureImageUrlWithDefaults instantiates a new SignatureImageUrl object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImageUrl

`func (o *SignatureImageUrl) GetImageUrl() string`

GetImageUrl returns the ImageUrl field if non-nil, zero value otherwise.

### GetImageUrlOk

`func (o *SignatureImageUrl) GetImageUrlOk() (*string, bool)`

GetImageUrlOk returns a tuple with the ImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageUrl

`func (o *SignatureImageUrl) SetImageUrl(v string)`

SetImageUrl sets ImageUrl field to given value.


### GetLocation

`func (o *SignatureImageUrl) GetLocation() SignatureLocationParam`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SignatureImageUrl) GetLocationOk() (*SignatureLocationParam, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SignatureImageUrl) SetLocation(v SignatureLocationParam)`

SetLocation sets Location field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


