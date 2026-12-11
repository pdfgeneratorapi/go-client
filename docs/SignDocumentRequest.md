# SignDocumentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileUrl** | **string** | Public HTTPS URL to a PDF document, up to 20 MB | 
**Name** | Pointer to **string** | Name for the PDF file | [optional] 
**Output** | Pointer to **string** | Returned document output format | [optional] [default to "base64"]
**Signer** | Pointer to [**NullableSignerParam**](SignerParam.md) |  | [optional] 
**Signature** | Pointer to [**NullableSignatureParam**](SignatureParam.md) |  | [optional] 
**FileBase64** | **string** | PDF document in base64 encoded string format, up to 20 MB | 

## Methods

### NewSignDocumentRequest

`func NewSignDocumentRequest(fileUrl string, fileBase64 string, ) *SignDocumentRequest`

NewSignDocumentRequest instantiates a new SignDocumentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignDocumentRequestWithDefaults

`func NewSignDocumentRequestWithDefaults() *SignDocumentRequest`

NewSignDocumentRequestWithDefaults instantiates a new SignDocumentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileUrl

`func (o *SignDocumentRequest) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *SignDocumentRequest) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *SignDocumentRequest) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.


### GetName

`func (o *SignDocumentRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SignDocumentRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SignDocumentRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SignDocumentRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOutput

`func (o *SignDocumentRequest) GetOutput() string`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *SignDocumentRequest) GetOutputOk() (*string, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *SignDocumentRequest) SetOutput(v string)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *SignDocumentRequest) HasOutput() bool`

HasOutput returns a boolean if a field has been set.

### GetSigner

`func (o *SignDocumentRequest) GetSigner() SignerParam`

GetSigner returns the Signer field if non-nil, zero value otherwise.

### GetSignerOk

`func (o *SignDocumentRequest) GetSignerOk() (*SignerParam, bool)`

GetSignerOk returns a tuple with the Signer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigner

`func (o *SignDocumentRequest) SetSigner(v SignerParam)`

SetSigner sets Signer field to given value.

### HasSigner

`func (o *SignDocumentRequest) HasSigner() bool`

HasSigner returns a boolean if a field has been set.

### SetSignerNil

`func (o *SignDocumentRequest) SetSignerNil(b bool)`

 SetSignerNil sets the value for Signer to be an explicit nil

### UnsetSigner
`func (o *SignDocumentRequest) UnsetSigner()`

UnsetSigner ensures that no value is present for Signer, not even an explicit nil
### GetSignature

`func (o *SignDocumentRequest) GetSignature() SignatureParam`

GetSignature returns the Signature field if non-nil, zero value otherwise.

### GetSignatureOk

`func (o *SignDocumentRequest) GetSignatureOk() (*SignatureParam, bool)`

GetSignatureOk returns a tuple with the Signature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignature

`func (o *SignDocumentRequest) SetSignature(v SignatureParam)`

SetSignature sets Signature field to given value.

### HasSignature

`func (o *SignDocumentRequest) HasSignature() bool`

HasSignature returns a boolean if a field has been set.

### SetSignatureNil

`func (o *SignDocumentRequest) SetSignatureNil(b bool)`

 SetSignatureNil sets the value for Signature to be an explicit nil

### UnsetSignature
`func (o *SignDocumentRequest) UnsetSignature()`

UnsetSignature ensures that no value is present for Signature, not even an explicit nil
### GetFileBase64

`func (o *SignDocumentRequest) GetFileBase64() string`

GetFileBase64 returns the FileBase64 field if non-nil, zero value otherwise.

### GetFileBase64Ok

`func (o *SignDocumentRequest) GetFileBase64Ok() (*string, bool)`

GetFileBase64Ok returns a tuple with the FileBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileBase64

`func (o *SignDocumentRequest) SetFileBase64(v string)`

SetFileBase64 sets FileBase64 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


