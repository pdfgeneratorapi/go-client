# SignUrl

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileUrl** | **string** | Public HTTPS URL to a PDF document, up to 20 MB | 
**Name** | Pointer to **string** | Name for the PDF file | [optional] 
**Output** | Pointer to **string** | Returned document output format | [optional] [default to "base64"]
**Signer** | Pointer to [**NullableSignerParam**](SignerParam.md) |  | [optional] 
**Signature** | Pointer to [**NullableSignatureParam**](SignatureParam.md) |  | [optional] 

## Methods

### NewSignUrl

`func NewSignUrl(fileUrl string, ) *SignUrl`

NewSignUrl instantiates a new SignUrl object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignUrlWithDefaults

`func NewSignUrlWithDefaults() *SignUrl`

NewSignUrlWithDefaults instantiates a new SignUrl object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileUrl

`func (o *SignUrl) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *SignUrl) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *SignUrl) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.


### GetName

`func (o *SignUrl) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SignUrl) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SignUrl) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SignUrl) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOutput

`func (o *SignUrl) GetOutput() string`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *SignUrl) GetOutputOk() (*string, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *SignUrl) SetOutput(v string)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *SignUrl) HasOutput() bool`

HasOutput returns a boolean if a field has been set.

### GetSigner

`func (o *SignUrl) GetSigner() SignerParam`

GetSigner returns the Signer field if non-nil, zero value otherwise.

### GetSignerOk

`func (o *SignUrl) GetSignerOk() (*SignerParam, bool)`

GetSignerOk returns a tuple with the Signer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigner

`func (o *SignUrl) SetSigner(v SignerParam)`

SetSigner sets Signer field to given value.

### HasSigner

`func (o *SignUrl) HasSigner() bool`

HasSigner returns a boolean if a field has been set.

### SetSignerNil

`func (o *SignUrl) SetSignerNil(b bool)`

 SetSignerNil sets the value for Signer to be an explicit nil

### UnsetSigner
`func (o *SignUrl) UnsetSigner()`

UnsetSigner ensures that no value is present for Signer, not even an explicit nil
### GetSignature

`func (o *SignUrl) GetSignature() SignatureParam`

GetSignature returns the Signature field if non-nil, zero value otherwise.

### GetSignatureOk

`func (o *SignUrl) GetSignatureOk() (*SignatureParam, bool)`

GetSignatureOk returns a tuple with the Signature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignature

`func (o *SignUrl) SetSignature(v SignatureParam)`

SetSignature sets Signature field to given value.

### HasSignature

`func (o *SignUrl) HasSignature() bool`

HasSignature returns a boolean if a field has been set.

### SetSignatureNil

`func (o *SignUrl) SetSignatureNil(b bool)`

 SetSignatureNil sets the value for Signature to be an explicit nil

### UnsetSignature
`func (o *SignUrl) UnsetSignature()`

UnsetSignature ensures that no value is present for Signature, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


