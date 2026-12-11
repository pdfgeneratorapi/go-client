# SignatureImageBase64

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ImageBase64** | **string** | PNG image in base64 encoded string format, up to 2 MB | 
**Location** | [**SignatureLocationParam**](SignatureLocationParam.md) |  | 

## Methods

### NewSignatureImageBase64

`func NewSignatureImageBase64(imageBase64 string, location SignatureLocationParam, ) *SignatureImageBase64`

NewSignatureImageBase64 instantiates a new SignatureImageBase64 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignatureImageBase64WithDefaults

`func NewSignatureImageBase64WithDefaults() *SignatureImageBase64`

NewSignatureImageBase64WithDefaults instantiates a new SignatureImageBase64 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImageBase64

`func (o *SignatureImageBase64) GetImageBase64() string`

GetImageBase64 returns the ImageBase64 field if non-nil, zero value otherwise.

### GetImageBase64Ok

`func (o *SignatureImageBase64) GetImageBase64Ok() (*string, bool)`

GetImageBase64Ok returns a tuple with the ImageBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageBase64

`func (o *SignatureImageBase64) SetImageBase64(v string)`

SetImageBase64 sets ImageBase64 field to given value.


### GetLocation

`func (o *SignatureImageBase64) GetLocation() SignatureLocationParam`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SignatureImageBase64) GetLocationOk() (*SignatureLocationParam, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SignatureImageBase64) SetLocation(v SignatureLocationParam)`

SetLocation sets Location field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


