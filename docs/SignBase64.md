# SignBase64

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileBase64** | **string** | PDF document in base64 encoded string format, up to 20 MB | 
**Name** | Pointer to **string** | Name for the PDF file | [optional] 
**Output** | Pointer to **string** | Returned document output format | [optional] [default to "base64"]
**Signer** | Pointer to [**NullableSignerParam**](SignerParam.md) |  | [optional] 
**Signature** | Pointer to [**NullableSignatureParam**](SignatureParam.md) |  | [optional] 

## Methods

### NewSignBase64

`func NewSignBase64(fileBase64 string, ) *SignBase64`

NewSignBase64 instantiates a new SignBase64 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignBase64WithDefaults

`func NewSignBase64WithDefaults() *SignBase64`

NewSignBase64WithDefaults instantiates a new SignBase64 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileBase64

`func (o *SignBase64) GetFileBase64() string`

GetFileBase64 returns the FileBase64 field if non-nil, zero value otherwise.

### GetFileBase64Ok

`func (o *SignBase64) GetFileBase64Ok() (*string, bool)`

GetFileBase64Ok returns a tuple with the FileBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileBase64

`func (o *SignBase64) SetFileBase64(v string)`

SetFileBase64 sets FileBase64 field to given value.


### GetName

`func (o *SignBase64) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SignBase64) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SignBase64) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SignBase64) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOutput

`func (o *SignBase64) GetOutput() string`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *SignBase64) GetOutputOk() (*string, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *SignBase64) SetOutput(v string)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *SignBase64) HasOutput() bool`

HasOutput returns a boolean if a field has been set.

### GetSigner

`func (o *SignBase64) GetSigner() SignerParam`

GetSigner returns the Signer field if non-nil, zero value otherwise.

### GetSignerOk

`func (o *SignBase64) GetSignerOk() (*SignerParam, bool)`

GetSignerOk returns a tuple with the Signer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigner

`func (o *SignBase64) SetSigner(v SignerParam)`

SetSigner sets Signer field to given value.

### HasSigner

`func (o *SignBase64) HasSigner() bool`

HasSigner returns a boolean if a field has been set.

### SetSignerNil

`func (o *SignBase64) SetSignerNil(b bool)`

 SetSignerNil sets the value for Signer to be an explicit nil

### UnsetSigner
`func (o *SignBase64) UnsetSigner()`

UnsetSigner ensures that no value is present for Signer, not even an explicit nil
### GetSignature

`func (o *SignBase64) GetSignature() SignatureParam`

GetSignature returns the Signature field if non-nil, zero value otherwise.

### GetSignatureOk

`func (o *SignBase64) GetSignatureOk() (*SignatureParam, bool)`

GetSignatureOk returns a tuple with the Signature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignature

`func (o *SignBase64) SetSignature(v SignatureParam)`

SetSignature sets Signature field to given value.

### HasSignature

`func (o *SignBase64) HasSignature() bool`

HasSignature returns a boolean if a field has been set.

### SetSignatureNil

`func (o *SignBase64) SetSignatureNil(b bool)`

 SetSignatureNil sets the value for Signature to be an explicit nil

### UnsetSignature
`func (o *SignBase64) UnsetSignature()`

UnsetSignature ensures that no value is present for Signature, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


