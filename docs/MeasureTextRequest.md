# MeasureTextRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Unit** | Pointer to **string** | The unit of every width and height, given and returned. | [optional] [default to "cm"]
**Texts** | [**[]MeasureTextRequestTextsInner**](MeasureTextRequestTextsInner.md) | The texts to measure, at most 20. | 

## Methods

### NewMeasureTextRequest

`func NewMeasureTextRequest(texts []MeasureTextRequestTextsInner, ) *MeasureTextRequest`

NewMeasureTextRequest instantiates a new MeasureTextRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeasureTextRequestWithDefaults

`func NewMeasureTextRequestWithDefaults() *MeasureTextRequest`

NewMeasureTextRequestWithDefaults instantiates a new MeasureTextRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUnit

`func (o *MeasureTextRequest) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *MeasureTextRequest) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *MeasureTextRequest) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *MeasureTextRequest) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetTexts

`func (o *MeasureTextRequest) GetTexts() []MeasureTextRequestTextsInner`

GetTexts returns the Texts field if non-nil, zero value otherwise.

### GetTextsOk

`func (o *MeasureTextRequest) GetTextsOk() (*[]MeasureTextRequestTextsInner, bool)`

GetTextsOk returns a tuple with the Texts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTexts

`func (o *MeasureTextRequest) SetTexts(v []MeasureTextRequestTextsInner)`

SetTexts sets Texts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


