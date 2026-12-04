# PrefillParam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IdCode** | Pointer to **string** |  | [optional] 
**FirstName** | Pointer to **string** |  | [optional] 
**LastName** | Pointer to **string** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**SignatureId** | Pointer to **string** |  | [optional] 
**Editable** | Pointer to **bool** |  | [optional] [default to true]
**SignatureType** | Pointer to **NullableString** | How the document is signed: &#x60;draw&#x60;, the signer draws their signature; &#x60;simple-electronic-signature&#x60;, the signed document is sealed with a Simple Electronic Signature; &#x60;draw-simple-electronic-signature&#x60;, both. Null for the organization&#39;s signing settings. The two with a Simple Electronic Signature need it on the pricing plan; without it, the request is refused with a 422. | [optional] 

## Methods

### NewPrefillParam

`func NewPrefillParam() *PrefillParam`

NewPrefillParam instantiates a new PrefillParam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrefillParamWithDefaults

`func NewPrefillParamWithDefaults() *PrefillParam`

NewPrefillParamWithDefaults instantiates a new PrefillParam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdCode

`func (o *PrefillParam) GetIdCode() string`

GetIdCode returns the IdCode field if non-nil, zero value otherwise.

### GetIdCodeOk

`func (o *PrefillParam) GetIdCodeOk() (*string, bool)`

GetIdCodeOk returns a tuple with the IdCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdCode

`func (o *PrefillParam) SetIdCode(v string)`

SetIdCode sets IdCode field to given value.

### HasIdCode

`func (o *PrefillParam) HasIdCode() bool`

HasIdCode returns a boolean if a field has been set.

### GetFirstName

`func (o *PrefillParam) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *PrefillParam) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *PrefillParam) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *PrefillParam) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *PrefillParam) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *PrefillParam) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *PrefillParam) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *PrefillParam) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetEmail

`func (o *PrefillParam) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *PrefillParam) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *PrefillParam) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *PrefillParam) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetSignatureId

`func (o *PrefillParam) GetSignatureId() string`

GetSignatureId returns the SignatureId field if non-nil, zero value otherwise.

### GetSignatureIdOk

`func (o *PrefillParam) GetSignatureIdOk() (*string, bool)`

GetSignatureIdOk returns a tuple with the SignatureId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureId

`func (o *PrefillParam) SetSignatureId(v string)`

SetSignatureId sets SignatureId field to given value.

### HasSignatureId

`func (o *PrefillParam) HasSignatureId() bool`

HasSignatureId returns a boolean if a field has been set.

### GetEditable

`func (o *PrefillParam) GetEditable() bool`

GetEditable returns the Editable field if non-nil, zero value otherwise.

### GetEditableOk

`func (o *PrefillParam) GetEditableOk() (*bool, bool)`

GetEditableOk returns a tuple with the Editable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditable

`func (o *PrefillParam) SetEditable(v bool)`

SetEditable sets Editable field to given value.

### HasEditable

`func (o *PrefillParam) HasEditable() bool`

HasEditable returns a boolean if a field has been set.

### GetSignatureType

`func (o *PrefillParam) GetSignatureType() string`

GetSignatureType returns the SignatureType field if non-nil, zero value otherwise.

### GetSignatureTypeOk

`func (o *PrefillParam) GetSignatureTypeOk() (*string, bool)`

GetSignatureTypeOk returns a tuple with the SignatureType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureType

`func (o *PrefillParam) SetSignatureType(v string)`

SetSignatureType sets SignatureType field to given value.

### HasSignatureType

`func (o *PrefillParam) HasSignatureType() bool`

HasSignatureType returns a boolean if a field has been set.

### SetSignatureTypeNil

`func (o *PrefillParam) SetSignatureTypeNil(b bool)`

 SetSignatureTypeNil sets the value for SignatureType to be an explicit nil

### UnsetSignatureType
`func (o *PrefillParam) UnsetSignatureType()`

UnsetSignatureType ensures that no value is present for SignatureType, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


