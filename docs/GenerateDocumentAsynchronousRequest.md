# GenerateDocumentAsynchronousRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Template** | Pointer to [**TemplateParam**](TemplateParam.md) |  | [optional] 
**Callback** | [**CallbackParam**](CallbackParam.md) |  | 
**Format** | Pointer to [**FormatParam**](FormatParam.md) |  | [optional] [default to FORMATPARAM_PDF]
**Output** | Pointer to [**AsyncOutputParam**](AsyncOutputParam.md) |  | [optional] [default to ASYNCOUTPUTPARAM_BASE64]
**Name** | Pointer to **string** | Generated document name (optional) | [optional] [default to ""]
**Testing** | Pointer to **bool** | When set to true the generation is not counted as merge (monthly usage), but a large PREVIEW stamp is added. | [optional] [default to false]
**MakeAccessible** | Pointer to **bool** | Enables semantic document tagging. When enabled, a separate Make Accessible action is executed, which consumes additional credits. PDF output only; not applied when &#x60;testing&#x60; is true. | [optional] [default to false]
**Eseal** | Pointer to **NullableBool** | Seals the generated PDF with a digital signature (PAdES B-T) that carries a trusted RFC 3161 timestamp and your organization&#39;s name, so anyone can verify that the document has not changed since it was generated. The seal is applied last, after Make Accessible. Available for PDF documents only, and skipped in preview mode (&#x60;testing&#x60;). When enabled, a separate Sign document action is executed, which consumes additional credits. Requires the Simple Electronic Signature feature in your pricing plan, turned on in Document settings. | [optional] [default to false]
**Print** | Pointer to **bool** | When set to true, the PDF opens the print dialog when it is opened in a viewer. | [optional] [default to false]
**EmptyLabels** | Pointer to **int32** | Number of label positions to leave empty at the start of the first sheet. Only applies to label templates. | [optional] [default to 0]
**Attachments** | Pointer to [**[]AttachmentsParamInner**](AttachmentsParamInner.md) | Files embedded into the generated PDF as attachments. Only PDF and XML files are accepted. | [optional] 
**Metadata** | Pointer to [**MetadataParam**](MetadataParam.md) |  | [optional] 
**DisplayMode** | Pointer to [**NullableDisplayModeParam**](DisplayModeParam.md) |  | [optional] 

## Methods

### NewGenerateDocumentAsynchronousRequest

`func NewGenerateDocumentAsynchronousRequest(callback CallbackParam, ) *GenerateDocumentAsynchronousRequest`

NewGenerateDocumentAsynchronousRequest instantiates a new GenerateDocumentAsynchronousRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGenerateDocumentAsynchronousRequestWithDefaults

`func NewGenerateDocumentAsynchronousRequestWithDefaults() *GenerateDocumentAsynchronousRequest`

NewGenerateDocumentAsynchronousRequestWithDefaults instantiates a new GenerateDocumentAsynchronousRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTemplate

`func (o *GenerateDocumentAsynchronousRequest) GetTemplate() TemplateParam`

GetTemplate returns the Template field if non-nil, zero value otherwise.

### GetTemplateOk

`func (o *GenerateDocumentAsynchronousRequest) GetTemplateOk() (*TemplateParam, bool)`

GetTemplateOk returns a tuple with the Template field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplate

`func (o *GenerateDocumentAsynchronousRequest) SetTemplate(v TemplateParam)`

SetTemplate sets Template field to given value.

### HasTemplate

`func (o *GenerateDocumentAsynchronousRequest) HasTemplate() bool`

HasTemplate returns a boolean if a field has been set.

### GetCallback

`func (o *GenerateDocumentAsynchronousRequest) GetCallback() CallbackParam`

GetCallback returns the Callback field if non-nil, zero value otherwise.

### GetCallbackOk

`func (o *GenerateDocumentAsynchronousRequest) GetCallbackOk() (*CallbackParam, bool)`

GetCallbackOk returns a tuple with the Callback field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallback

`func (o *GenerateDocumentAsynchronousRequest) SetCallback(v CallbackParam)`

SetCallback sets Callback field to given value.


### GetFormat

`func (o *GenerateDocumentAsynchronousRequest) GetFormat() FormatParam`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *GenerateDocumentAsynchronousRequest) GetFormatOk() (*FormatParam, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *GenerateDocumentAsynchronousRequest) SetFormat(v FormatParam)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *GenerateDocumentAsynchronousRequest) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetOutput

`func (o *GenerateDocumentAsynchronousRequest) GetOutput() AsyncOutputParam`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *GenerateDocumentAsynchronousRequest) GetOutputOk() (*AsyncOutputParam, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *GenerateDocumentAsynchronousRequest) SetOutput(v AsyncOutputParam)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *GenerateDocumentAsynchronousRequest) HasOutput() bool`

HasOutput returns a boolean if a field has been set.

### GetName

`func (o *GenerateDocumentAsynchronousRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GenerateDocumentAsynchronousRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GenerateDocumentAsynchronousRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GenerateDocumentAsynchronousRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTesting

`func (o *GenerateDocumentAsynchronousRequest) GetTesting() bool`

GetTesting returns the Testing field if non-nil, zero value otherwise.

### GetTestingOk

`func (o *GenerateDocumentAsynchronousRequest) GetTestingOk() (*bool, bool)`

GetTestingOk returns a tuple with the Testing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTesting

`func (o *GenerateDocumentAsynchronousRequest) SetTesting(v bool)`

SetTesting sets Testing field to given value.

### HasTesting

`func (o *GenerateDocumentAsynchronousRequest) HasTesting() bool`

HasTesting returns a boolean if a field has been set.

### GetMakeAccessible

`func (o *GenerateDocumentAsynchronousRequest) GetMakeAccessible() bool`

GetMakeAccessible returns the MakeAccessible field if non-nil, zero value otherwise.

### GetMakeAccessibleOk

`func (o *GenerateDocumentAsynchronousRequest) GetMakeAccessibleOk() (*bool, bool)`

GetMakeAccessibleOk returns a tuple with the MakeAccessible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMakeAccessible

`func (o *GenerateDocumentAsynchronousRequest) SetMakeAccessible(v bool)`

SetMakeAccessible sets MakeAccessible field to given value.

### HasMakeAccessible

`func (o *GenerateDocumentAsynchronousRequest) HasMakeAccessible() bool`

HasMakeAccessible returns a boolean if a field has been set.

### GetEseal

`func (o *GenerateDocumentAsynchronousRequest) GetEseal() bool`

GetEseal returns the Eseal field if non-nil, zero value otherwise.

### GetEsealOk

`func (o *GenerateDocumentAsynchronousRequest) GetEsealOk() (*bool, bool)`

GetEsealOk returns a tuple with the Eseal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEseal

`func (o *GenerateDocumentAsynchronousRequest) SetEseal(v bool)`

SetEseal sets Eseal field to given value.

### HasEseal

`func (o *GenerateDocumentAsynchronousRequest) HasEseal() bool`

HasEseal returns a boolean if a field has been set.

### SetEsealNil

`func (o *GenerateDocumentAsynchronousRequest) SetEsealNil(b bool)`

 SetEsealNil sets the value for Eseal to be an explicit nil

### UnsetEseal
`func (o *GenerateDocumentAsynchronousRequest) UnsetEseal()`

UnsetEseal ensures that no value is present for Eseal, not even an explicit nil
### GetPrint

`func (o *GenerateDocumentAsynchronousRequest) GetPrint() bool`

GetPrint returns the Print field if non-nil, zero value otherwise.

### GetPrintOk

`func (o *GenerateDocumentAsynchronousRequest) GetPrintOk() (*bool, bool)`

GetPrintOk returns a tuple with the Print field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrint

`func (o *GenerateDocumentAsynchronousRequest) SetPrint(v bool)`

SetPrint sets Print field to given value.

### HasPrint

`func (o *GenerateDocumentAsynchronousRequest) HasPrint() bool`

HasPrint returns a boolean if a field has been set.

### GetEmptyLabels

`func (o *GenerateDocumentAsynchronousRequest) GetEmptyLabels() int32`

GetEmptyLabels returns the EmptyLabels field if non-nil, zero value otherwise.

### GetEmptyLabelsOk

`func (o *GenerateDocumentAsynchronousRequest) GetEmptyLabelsOk() (*int32, bool)`

GetEmptyLabelsOk returns a tuple with the EmptyLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmptyLabels

`func (o *GenerateDocumentAsynchronousRequest) SetEmptyLabels(v int32)`

SetEmptyLabels sets EmptyLabels field to given value.

### HasEmptyLabels

`func (o *GenerateDocumentAsynchronousRequest) HasEmptyLabels() bool`

HasEmptyLabels returns a boolean if a field has been set.

### GetAttachments

`func (o *GenerateDocumentAsynchronousRequest) GetAttachments() []AttachmentsParamInner`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *GenerateDocumentAsynchronousRequest) GetAttachmentsOk() (*[]AttachmentsParamInner, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *GenerateDocumentAsynchronousRequest) SetAttachments(v []AttachmentsParamInner)`

SetAttachments sets Attachments field to given value.

### HasAttachments

`func (o *GenerateDocumentAsynchronousRequest) HasAttachments() bool`

HasAttachments returns a boolean if a field has been set.

### GetMetadata

`func (o *GenerateDocumentAsynchronousRequest) GetMetadata() MetadataParam`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *GenerateDocumentAsynchronousRequest) GetMetadataOk() (*MetadataParam, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *GenerateDocumentAsynchronousRequest) SetMetadata(v MetadataParam)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *GenerateDocumentAsynchronousRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetDisplayMode

`func (o *GenerateDocumentAsynchronousRequest) GetDisplayMode() DisplayModeParam`

GetDisplayMode returns the DisplayMode field if non-nil, zero value otherwise.

### GetDisplayModeOk

`func (o *GenerateDocumentAsynchronousRequest) GetDisplayModeOk() (*DisplayModeParam, bool)`

GetDisplayModeOk returns a tuple with the DisplayMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayMode

`func (o *GenerateDocumentAsynchronousRequest) SetDisplayMode(v DisplayModeParam)`

SetDisplayMode sets DisplayMode field to given value.

### HasDisplayMode

`func (o *GenerateDocumentAsynchronousRequest) HasDisplayMode() bool`

HasDisplayMode returns a boolean if a field has been set.

### SetDisplayModeNil

`func (o *GenerateDocumentAsynchronousRequest) SetDisplayModeNil(b bool)`

 SetDisplayModeNil sets the value for DisplayMode to be an explicit nil

### UnsetDisplayMode
`func (o *GenerateDocumentAsynchronousRequest) UnsetDisplayMode()`

UnsetDisplayMode ensures that no value is present for DisplayMode, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


