# SignatureLocationParam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | **int32** | Page number, starting from 1 | 
**Left** | **float32** | Distance from the left edge of the page to the left edge of the image, in &#x60;unit&#x60; | 
**Bottom** | **float32** | Distance from the bottom edge of the page to the bottom edge of the image, in &#x60;unit&#x60; | 
**Width** | Pointer to **float32** | Width of the image box, in &#x60;unit&#x60;. Left out, it follows &#x60;height&#x60; and the image&#39;s proportions; with both left out, the image is shown at 96 DPI. | [optional] 
**Height** | Pointer to **float32** | Height of the image box, in &#x60;unit&#x60;. Left out, it follows &#x60;width&#x60; and the image&#39;s proportions. With both set, the image is fitted inside the box without distortion and centered. | [optional] 
**Unit** | Pointer to **string** | Unit of &#x60;left&#x60;, &#x60;bottom&#x60;, &#x60;width&#x60; and &#x60;height&#x60; | [optional] [default to "cm"]

## Methods

### NewSignatureLocationParam

`func NewSignatureLocationParam(page int32, left float32, bottom float32, ) *SignatureLocationParam`

NewSignatureLocationParam instantiates a new SignatureLocationParam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignatureLocationParamWithDefaults

`func NewSignatureLocationParamWithDefaults() *SignatureLocationParam`

NewSignatureLocationParamWithDefaults instantiates a new SignatureLocationParam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *SignatureLocationParam) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *SignatureLocationParam) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *SignatureLocationParam) SetPage(v int32)`

SetPage sets Page field to given value.


### GetLeft

`func (o *SignatureLocationParam) GetLeft() float32`

GetLeft returns the Left field if non-nil, zero value otherwise.

### GetLeftOk

`func (o *SignatureLocationParam) GetLeftOk() (*float32, bool)`

GetLeftOk returns a tuple with the Left field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeft

`func (o *SignatureLocationParam) SetLeft(v float32)`

SetLeft sets Left field to given value.


### GetBottom

`func (o *SignatureLocationParam) GetBottom() float32`

GetBottom returns the Bottom field if non-nil, zero value otherwise.

### GetBottomOk

`func (o *SignatureLocationParam) GetBottomOk() (*float32, bool)`

GetBottomOk returns a tuple with the Bottom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBottom

`func (o *SignatureLocationParam) SetBottom(v float32)`

SetBottom sets Bottom field to given value.


### GetWidth

`func (o *SignatureLocationParam) GetWidth() float32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *SignatureLocationParam) GetWidthOk() (*float32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *SignatureLocationParam) SetWidth(v float32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *SignatureLocationParam) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetHeight

`func (o *SignatureLocationParam) GetHeight() float32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *SignatureLocationParam) GetHeightOk() (*float32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *SignatureLocationParam) SetHeight(v float32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *SignatureLocationParam) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetUnit

`func (o *SignatureLocationParam) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *SignatureLocationParam) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *SignatureLocationParam) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *SignatureLocationParam) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


