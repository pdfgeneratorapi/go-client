# SignerParam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IdCode** | Pointer to **string** | Signer&#39;s personal identification code | [optional] 
**FirstName** | Pointer to **string** | Signer&#39;s first name | [optional] 
**LastName** | Pointer to **string** | Signer&#39;s last name | [optional] 
**Email** | Pointer to **string** | Signer&#39;s email address | [optional] 
**SignatureId** | Pointer to **string** | Name of the signature field, without periods. If the document has an empty signature field with this name, the signature fills it, and a &#x60;signature&#x60; image goes in that field&#39;s box. The image&#39;s &#x60;location&#x60; is still required, because its &#x60;page&#x60; must exist in the document and it places the image when the document has no field with this name. A field that is already signed is rejected. Left out, a unique name is generated. | [optional] 

## Methods

### NewSignerParam

`func NewSignerParam() *SignerParam`

NewSignerParam instantiates a new SignerParam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignerParamWithDefaults

`func NewSignerParamWithDefaults() *SignerParam`

NewSignerParamWithDefaults instantiates a new SignerParam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdCode

`func (o *SignerParam) GetIdCode() string`

GetIdCode returns the IdCode field if non-nil, zero value otherwise.

### GetIdCodeOk

`func (o *SignerParam) GetIdCodeOk() (*string, bool)`

GetIdCodeOk returns a tuple with the IdCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdCode

`func (o *SignerParam) SetIdCode(v string)`

SetIdCode sets IdCode field to given value.

### HasIdCode

`func (o *SignerParam) HasIdCode() bool`

HasIdCode returns a boolean if a field has been set.

### GetFirstName

`func (o *SignerParam) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *SignerParam) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *SignerParam) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *SignerParam) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *SignerParam) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *SignerParam) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *SignerParam) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *SignerParam) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetEmail

`func (o *SignerParam) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SignerParam) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SignerParam) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *SignerParam) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetSignatureId

`func (o *SignerParam) GetSignatureId() string`

GetSignatureId returns the SignatureId field if non-nil, zero value otherwise.

### GetSignatureIdOk

`func (o *SignerParam) GetSignatureIdOk() (*string, bool)`

GetSignatureIdOk returns a tuple with the SignatureId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureId

`func (o *SignerParam) SetSignatureId(v string)`

SetSignatureId sets SignatureId field to given value.

### HasSignatureId

`func (o *SignerParam) HasSignatureId() bool`

HasSignatureId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


