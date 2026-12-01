# MeasureTextRequestTextsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Text** | **string** | The text, as it will be printed. | 
**Width** | **float32** | The width of the text box, without padding or border, in &#x60;unit&#x60;. | 
**FontSize** | **int32** | The font size in pixels, as a text component&#39;s &#x60;fontSize&#x60;. | 
**FontFamily** | Pointer to **string** | A font &#x60;id&#x60; from &#x60;GET /fonts&#x60;. | [optional] [default to "opensans"]
**FontType** | Pointer to **[]string** | The font styles that change the text&#39;s width. | [optional] 
**LineHeight** | Pointer to **float32** | The line height relative to the font size, as a text component&#39;s &#x60;lineHeight&#x60;. | [optional] [default to 1.15]
**LetterSpacing** | Pointer to **float32** | The space added between characters, in pixels, as a text component&#39;s &#x60;letterSpacing&#x60;; a negative value tightens them. The width, lines and height include it. | [optional] [default to 0]

## Methods

### NewMeasureTextRequestTextsInner

`func NewMeasureTextRequestTextsInner(text string, width float32, fontSize int32, ) *MeasureTextRequestTextsInner`

NewMeasureTextRequestTextsInner instantiates a new MeasureTextRequestTextsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeasureTextRequestTextsInnerWithDefaults

`func NewMeasureTextRequestTextsInnerWithDefaults() *MeasureTextRequestTextsInner`

NewMeasureTextRequestTextsInnerWithDefaults instantiates a new MeasureTextRequestTextsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetText

`func (o *MeasureTextRequestTextsInner) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *MeasureTextRequestTextsInner) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *MeasureTextRequestTextsInner) SetText(v string)`

SetText sets Text field to given value.


### GetWidth

`func (o *MeasureTextRequestTextsInner) GetWidth() float32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *MeasureTextRequestTextsInner) GetWidthOk() (*float32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *MeasureTextRequestTextsInner) SetWidth(v float32)`

SetWidth sets Width field to given value.


### GetFontSize

`func (o *MeasureTextRequestTextsInner) GetFontSize() int32`

GetFontSize returns the FontSize field if non-nil, zero value otherwise.

### GetFontSizeOk

`func (o *MeasureTextRequestTextsInner) GetFontSizeOk() (*int32, bool)`

GetFontSizeOk returns a tuple with the FontSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSize

`func (o *MeasureTextRequestTextsInner) SetFontSize(v int32)`

SetFontSize sets FontSize field to given value.


### GetFontFamily

`func (o *MeasureTextRequestTextsInner) GetFontFamily() string`

GetFontFamily returns the FontFamily field if non-nil, zero value otherwise.

### GetFontFamilyOk

`func (o *MeasureTextRequestTextsInner) GetFontFamilyOk() (*string, bool)`

GetFontFamilyOk returns a tuple with the FontFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontFamily

`func (o *MeasureTextRequestTextsInner) SetFontFamily(v string)`

SetFontFamily sets FontFamily field to given value.

### HasFontFamily

`func (o *MeasureTextRequestTextsInner) HasFontFamily() bool`

HasFontFamily returns a boolean if a field has been set.

### GetFontType

`func (o *MeasureTextRequestTextsInner) GetFontType() []string`

GetFontType returns the FontType field if non-nil, zero value otherwise.

### GetFontTypeOk

`func (o *MeasureTextRequestTextsInner) GetFontTypeOk() (*[]string, bool)`

GetFontTypeOk returns a tuple with the FontType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontType

`func (o *MeasureTextRequestTextsInner) SetFontType(v []string)`

SetFontType sets FontType field to given value.

### HasFontType

`func (o *MeasureTextRequestTextsInner) HasFontType() bool`

HasFontType returns a boolean if a field has been set.

### GetLineHeight

`func (o *MeasureTextRequestTextsInner) GetLineHeight() float32`

GetLineHeight returns the LineHeight field if non-nil, zero value otherwise.

### GetLineHeightOk

`func (o *MeasureTextRequestTextsInner) GetLineHeightOk() (*float32, bool)`

GetLineHeightOk returns a tuple with the LineHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineHeight

`func (o *MeasureTextRequestTextsInner) SetLineHeight(v float32)`

SetLineHeight sets LineHeight field to given value.

### HasLineHeight

`func (o *MeasureTextRequestTextsInner) HasLineHeight() bool`

HasLineHeight returns a boolean if a field has been set.

### GetLetterSpacing

`func (o *MeasureTextRequestTextsInner) GetLetterSpacing() float32`

GetLetterSpacing returns the LetterSpacing field if non-nil, zero value otherwise.

### GetLetterSpacingOk

`func (o *MeasureTextRequestTextsInner) GetLetterSpacingOk() (*float32, bool)`

GetLetterSpacingOk returns a tuple with the LetterSpacing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLetterSpacing

`func (o *MeasureTextRequestTextsInner) SetLetterSpacing(v float32)`

SetLetterSpacing sets LetterSpacing field to given value.

### HasLetterSpacing

`func (o *MeasureTextRequestTextsInner) HasLetterSpacing() bool`

HasLetterSpacing returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


