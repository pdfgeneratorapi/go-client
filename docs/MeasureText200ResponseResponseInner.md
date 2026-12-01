# MeasureText200ResponseResponseInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Width** | Pointer to **NullableFloat32** | The width of the text on one line, in &#x60;unit&#x60;, as it is drawn — its characters and the letter spacing between them. A text with line breaks is as wide as its widest line. With a negative &#x60;letterSpacing&#x60; it can be up to one spacing more than the narrowest width it fits on one line at, as lines are broken counting a spacing after the last character too. &#x60;null&#x60; for HTML. | [optional] 
**Height** | Pointer to **float32** | The height of the text at the given width, in &#x60;unit&#x60;; for plain text, &#x60;line_count&#x60; times &#x60;line_height&#x60;. | [optional] 
**LineHeight** | Pointer to **float32** | The height of one line, in &#x60;unit&#x60;. | [optional] 
**LineCount** | Pointer to **NullableInt32** | How many lines the text breaks into at the given width. &#x60;null&#x60; for HTML. | [optional] 
**Lines** | Pointer to **[]string** | The text of each line, where it breaks. &#x60;null&#x60; for HTML. | [optional] 
**FitsOnOneLine** | Pointer to **NullableBool** | Whether the text fits the width on one line. &#x60;null&#x60; for HTML. | [optional] 
**Html** | Pointer to **bool** | Whether the text contains HTML. | [optional] 

## Methods

### NewMeasureText200ResponseResponseInner

`func NewMeasureText200ResponseResponseInner() *MeasureText200ResponseResponseInner`

NewMeasureText200ResponseResponseInner instantiates a new MeasureText200ResponseResponseInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeasureText200ResponseResponseInnerWithDefaults

`func NewMeasureText200ResponseResponseInnerWithDefaults() *MeasureText200ResponseResponseInner`

NewMeasureText200ResponseResponseInnerWithDefaults instantiates a new MeasureText200ResponseResponseInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWidth

`func (o *MeasureText200ResponseResponseInner) GetWidth() float32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *MeasureText200ResponseResponseInner) GetWidthOk() (*float32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *MeasureText200ResponseResponseInner) SetWidth(v float32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *MeasureText200ResponseResponseInner) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### SetWidthNil

`func (o *MeasureText200ResponseResponseInner) SetWidthNil(b bool)`

 SetWidthNil sets the value for Width to be an explicit nil

### UnsetWidth
`func (o *MeasureText200ResponseResponseInner) UnsetWidth()`

UnsetWidth ensures that no value is present for Width, not even an explicit nil
### GetHeight

`func (o *MeasureText200ResponseResponseInner) GetHeight() float32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *MeasureText200ResponseResponseInner) GetHeightOk() (*float32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *MeasureText200ResponseResponseInner) SetHeight(v float32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *MeasureText200ResponseResponseInner) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetLineHeight

`func (o *MeasureText200ResponseResponseInner) GetLineHeight() float32`

GetLineHeight returns the LineHeight field if non-nil, zero value otherwise.

### GetLineHeightOk

`func (o *MeasureText200ResponseResponseInner) GetLineHeightOk() (*float32, bool)`

GetLineHeightOk returns a tuple with the LineHeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineHeight

`func (o *MeasureText200ResponseResponseInner) SetLineHeight(v float32)`

SetLineHeight sets LineHeight field to given value.

### HasLineHeight

`func (o *MeasureText200ResponseResponseInner) HasLineHeight() bool`

HasLineHeight returns a boolean if a field has been set.

### GetLineCount

`func (o *MeasureText200ResponseResponseInner) GetLineCount() int32`

GetLineCount returns the LineCount field if non-nil, zero value otherwise.

### GetLineCountOk

`func (o *MeasureText200ResponseResponseInner) GetLineCountOk() (*int32, bool)`

GetLineCountOk returns a tuple with the LineCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineCount

`func (o *MeasureText200ResponseResponseInner) SetLineCount(v int32)`

SetLineCount sets LineCount field to given value.

### HasLineCount

`func (o *MeasureText200ResponseResponseInner) HasLineCount() bool`

HasLineCount returns a boolean if a field has been set.

### SetLineCountNil

`func (o *MeasureText200ResponseResponseInner) SetLineCountNil(b bool)`

 SetLineCountNil sets the value for LineCount to be an explicit nil

### UnsetLineCount
`func (o *MeasureText200ResponseResponseInner) UnsetLineCount()`

UnsetLineCount ensures that no value is present for LineCount, not even an explicit nil
### GetLines

`func (o *MeasureText200ResponseResponseInner) GetLines() []string`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *MeasureText200ResponseResponseInner) GetLinesOk() (*[]string, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *MeasureText200ResponseResponseInner) SetLines(v []string)`

SetLines sets Lines field to given value.

### HasLines

`func (o *MeasureText200ResponseResponseInner) HasLines() bool`

HasLines returns a boolean if a field has been set.

### SetLinesNil

`func (o *MeasureText200ResponseResponseInner) SetLinesNil(b bool)`

 SetLinesNil sets the value for Lines to be an explicit nil

### UnsetLines
`func (o *MeasureText200ResponseResponseInner) UnsetLines()`

UnsetLines ensures that no value is present for Lines, not even an explicit nil
### GetFitsOnOneLine

`func (o *MeasureText200ResponseResponseInner) GetFitsOnOneLine() bool`

GetFitsOnOneLine returns the FitsOnOneLine field if non-nil, zero value otherwise.

### GetFitsOnOneLineOk

`func (o *MeasureText200ResponseResponseInner) GetFitsOnOneLineOk() (*bool, bool)`

GetFitsOnOneLineOk returns a tuple with the FitsOnOneLine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFitsOnOneLine

`func (o *MeasureText200ResponseResponseInner) SetFitsOnOneLine(v bool)`

SetFitsOnOneLine sets FitsOnOneLine field to given value.

### HasFitsOnOneLine

`func (o *MeasureText200ResponseResponseInner) HasFitsOnOneLine() bool`

HasFitsOnOneLine returns a boolean if a field has been set.

### SetFitsOnOneLineNil

`func (o *MeasureText200ResponseResponseInner) SetFitsOnOneLineNil(b bool)`

 SetFitsOnOneLineNil sets the value for FitsOnOneLine to be an explicit nil

### UnsetFitsOnOneLine
`func (o *MeasureText200ResponseResponseInner) UnsetFitsOnOneLine()`

UnsetFitsOnOneLine ensures that no value is present for FitsOnOneLine, not even an explicit nil
### GetHtml

`func (o *MeasureText200ResponseResponseInner) GetHtml() bool`

GetHtml returns the Html field if non-nil, zero value otherwise.

### GetHtmlOk

`func (o *MeasureText200ResponseResponseInner) GetHtmlOk() (*bool, bool)`

GetHtmlOk returns a tuple with the Html field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtml

`func (o *MeasureText200ResponseResponseInner) SetHtml(v bool)`

SetHtml sets Html field to given value.

### HasHtml

`func (o *MeasureText200ResponseResponseInner) HasHtml() bool`

HasHtml returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


