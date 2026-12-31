/*
PDF Generator API

# Introduction [PDF Generator API](https://pdfgeneratorapi.com) allows you easily generate transactional PDF documents and reduce the development and support costs by enabling your users to create and manage their document templates using a browser-based drag-and-drop document editor.  The PDF Generator API features a web API architecture, allowing you to code in the language of your choice. This API supports the JSON media type, and uses UTF-8 character encoding.  ## Base URL The base URL for all the API endpoints is `https://us1.pdfgeneratorapi.com/api/v4`  For example * `https://us1.pdfgeneratorapi.com/api/v4/templates` * `https://us1.pdfgeneratorapi.com/api/v4/workspaces` * `https://us1.pdfgeneratorapi.com/api/v4/templates/123123`  ## Editor PDF Generator API comes with a powerful drag & drop editor that allows to create any kind of document templates, from barcode labels to invoices, quotes and reports. You can find tutorials and videos from our [Support Portal](https://support.pdfgeneratorapi.com). * [Component specification](https://support.pdfgeneratorapi.com/en/category/components-1ffseaj/) * [Expression Language documentation](https://support.pdfgeneratorapi.com/en/category/expression-language-q203pa/) * [Frequently asked questions and answers](https://support.pdfgeneratorapi.com/en/category/qanda-1ov519d/)  ## Definitions  ### Organization Organization is a group of workspaces owned by your account.  ### Workspace Workspace contains templates. Each workspace has access to their own templates and organization default templates.  ### Master Workspace Master Workspace is the main/default workspace of your Organization. The Master Workspace identifier is the email you signed up with.  ### Default Template Default template is a template that is available for all workspaces by default. You can set the template access type under Page Setup. If template has \"Organization\" access then your users can use them from the \"New\" menu in the Editor.  ### Data Field Data Field is a placeholder for the specific data in your JSON data set. In this example JSON you can access the buyer name using Data Field `{paymentDetails::buyerName}`. The separator between depth levels is :: (two colons). When designing the template you don’t have to know every Data Field, our editor automatically extracts all the available fields from your data set and provides an easy way to insert them into the template. ``` {     \"documentNumber\": 1,     \"paymentDetails\": {         \"method\": \"Credit Card\",         \"buyerName\": \"John Smith\"     },     \"items\": [         {             \"id\": 1,             \"name\": \"Item one\"         }     ] } ```  ## Rate limiting Our API endpoints use IP-based rate limiting and allow you to make up to 2 requests per second and 60 requests per minute. If you make more requests, you will receive a response with HTTP code 429.  Response headers contain additional values:  | Header   | Description                    | |--------|--------------------------------| | X-RateLimit-Limit    | Maximum requests per minute                   | | X-RateLimit-Remaining    | The requests remaining in the current minute               | | Retry-After     | How many seconds you need to wait until you are allowed to make requests |  *  *  *  *  *  # Libraries and SDKs ## Postman Collection We have created a [Postman Collection](https://www.postman.com/pdfgeneratorapi/workspace/pdf-generator-api-public-workspace/overview) so you can easily test all the API endpoints without developing and code.   ## Client Libraries All our Client Libraries are auto-generated using [OpenAPI Generator](https://openapi-generator.tech/) which uses the OpenAPI v3 specification to automatically generate a client library in specific programming language.  * [PHP Client](https://github.com/pdfgeneratorapi/php-client) * [Java Client](https://github.com/pdfgeneratorapi/java-client) * [Ruby Client](https://github.com/pdfgeneratorapi/ruby-client) * [Python Client](https://github.com/pdfgeneratorapi/python-client) * [Javascript Client](https://github.com/pdfgeneratorapi/javascript-client)  We have validated the generated libraries, but let us know if you find any anomalies in the client code.  ## Model Context Protocol (MCP) Server Integrate document generation directly into your AI agents and LLM applications using our official Model Context Protocol (MCP) Server.  The MCP server provides a standardized interface that allows AI assistants (like Claude Desktop and other MCP-compatible clients) to securely interact with the PDF Generator API. With it, your AI applications can automatically fetch workspaces, retrieve templates, merge data, and generate PDF documents on the fly.  [Get PDF Generator API MCP Server](https://github.com/pdfgeneratorapi/mcp-server) *  *  *  *  *   # Authentication The PDF Generator API uses __JSON Web Tokens (JWT)__ to authenticate all API requests. These tokens offer a method to establish secure server-to-server authentication by transferring a compact JSON object with a signed payload of your account’s API Key and Secret. When authenticating to the PDF Generator API, a JWT should be generated uniquely by a __server-side application__ and included as a __Bearer Token__ in the header of each request.   <SecurityDefinitions />  ## Accessing your API Key and Secret You can find your __API Key__ and __API Secret__ from the __Account Settings__ page after you login to PDF Generator API [here](https://pdfgeneratorapi.com/login).  ## Creating a JWT JSON Web Tokens are composed of three sections: a header, a payload (containing a claim set), and a signature. The header and payload are JSON objects, which are serialized to UTF-8 bytes, then encoded using base64url encoding.  The JWT's header, payload, and signature are concatenated with periods (.). As a result, a JWT typically takes the following form: ``` {Base64url encoded header}.{Base64url encoded payload}.{Base64url encoded signature} ```  We recommend and support libraries provided on [jwt.io](https://jwt.io/). While other libraries can create JWT, these recommended libraries are the most robust.  ### Header Property `alg` defines which signing algorithm is being used. PDF Generator API users HS256. Property `typ` defines the type of token and it is always JWT. ``` {   \"alg\": \"HS256\",   \"typ\": \"JWT\" } ```  ### Payload The second part of the token is the payload, which contains the claims  or the pieces of information being passed about the user and any metadata required. It is mandatory to specify the following claims: * issuer (`iss`): Your API key * subject (`sub`): Workspace identifier * expiration time (`exp`): Timestamp (unix epoch time) until the token is valid. It is highly recommended to set the exp timestamp for a short period, i.e. a matter of seconds. This way, if a token is intercepted or shared, the token will only be valid for a short period of time.  ``` {   \"iss\": \"ad54aaff89ffdfeff178bb8a8f359b29fcb20edb56250b9f584aa2cb0162ed4a\",   \"sub\": \"demo.example@actualreports.com\",   \"exp\": 1586112639 } ```  ### Payload for Partners Our partners can send their unique identifier (provided by us) in JWT's partner_id claim. If the `partner_id` value is specified in the JWT, the organization making the request is automatically connected to the partner account. * Partner ID (`partner_id`): Unique identifier provide by PDF Generator API team  ``` {   \"iss\": \"ad54aaff89ffdfeff178bb8a8f359b29fcb20edb56250b9f584aa2cb0162ed4a\",   \"sub\": \"demo.example@actualreports.com\",   \"partner_id\": \"my-partner-identifier\",   \"exp\": 1586112639 } ```  ### Signature To create the signature part you have to take the encoded header, the encoded payload, a secret, the algorithm specified in the header, and sign that. The signature is used to verify the message wasn't changed along the way, and, in the case of tokens signed with a private key, it can also verify that the sender of the JWT is who it says it is. ``` HMACSHA256(     base64UrlEncode(header) + \".\" +     base64UrlEncode(payload),     API_SECRET) ```  ### Putting all together The output is three Base64-URL strings separated by dots. The following shows a JWT that has the previous header and payload encoded, and it is signed with a secret. ``` eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJhZDU0YWFmZjg5ZmZkZmVmZjE3OGJiOGE4ZjM1OWIyOWZjYjIwZWRiNTYyNTBiOWY1ODRhYTJjYjAxNjJlZDRhIiwic3ViIjoiZGVtby5leGFtcGxlQGFjdHVhbHJlcG9ydHMuY29tIn0.SxO-H7UYYYsclS8RGWO1qf0z1cB1m73wF9FLl9RCc1Q  // Base64 encoded header: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9 // Base64 encoded payload: eyJpc3MiOiJhZDU0YWFmZjg5ZmZkZmVmZjE3OGJiOGE4ZjM1OWIyOWZjYjIwZWRiNTYyNTBiOWY1ODRhYTJjYjAxNjJlZDRhIiwic3ViIjoiZGVtby5leGFtcGxlQGFjdHVhbHJlcG9ydHMuY29tIn0 // Signature: SxO-H7UYYYsclS8RGWO1qf0z1cB1m73wF9FLl9RCc1Q ```  ## Temporary JWTs You can create a temporary token in [Account Settings](https://pdfgeneratorapi.com/account/organization) page after you login to PDF Generator API. The generated token uses your email address as the subject (`sub`) value and is valid for __15 minutes__. You can also use [jwt.io](https://jwt.io/) to generate test tokens for your API calls. These test tokens should never be used in production applications. *  *  *  *  *  # Error codes  Every error response is a JSON object with a `message` string. Request validation failures (422) also include an `errors` object keyed by the field that failed.  ```json {   \"message\": \"The identifier field is required.\",   \"errors\": {     \"identifier\": [\"The identifier field is required.\"]   } } ```  | Code   | Description                    | |--------|--------------------------------| | 400    | Bad Request                    | | 401    | Unauthorized                   | | 402    | Payment Required               | | 403    | Forbidden                      | | 404    | Not Found                      | | 405    | Method Not Allowed             | | 409    | Conflict                       | | 410    | Gone                           | | 422    | Unprocessable Entity           | | 429    | Too Many Requests              | | 500    | Internal Server Error          | | 503    | Service Unavailable            |  ## 401 Unauthorized | Description                                                                       | |-----------------------------------------------------------------------------------| | Authentication failed: JWT Token missing.                                         | | Authentication failed: Malformed JWT Token.                                       | | Authentication failed: Expired JWT Token.                                         | | Authentication failed: Invalid workspace.                                         | | Authentication failed: Invalid organization.                                      | | Authentication failed: This application no longer has access to the workspace.   | | Authentication failed: The sub field is required. (also `iss` and `exp`)          |  ## 402 Payment Required | Description                                                                       | |-----------------------------------------------------------------------------------| | Your account is suspended, please upgrade your account or contact support@pdfgeneratorapi.com. |  ## 403 Forbidden | Description                                                                       | |-----------------------------------------------------------------------------------| | You don't have permission to access this content. Please get in touch with your organization administrator to update your access permissions. | | This application was not granted permission for this request.                    | | Deleting own user is not allowed.                                                 | | Deleting organization owner is not allowed.                                       |  ## 404 Not Found | Description                                                                       | |-----------------------------------------------------------------------------------| | Entity not found.                                                                 | | Route not found.                                                                  | | Workspace doesn’t have access to read the template.                               |  ## 422 Unprocessable Entity | Description                                                                       | |-----------------------------------------------------------------------------------| | Unable to parse JSON, please check formatting.                                    | | Template id should be a numeric value.                                            | | The per page must be at least 1. (with `errors.per_page`)                         | | The data URL could not be loaded. (with the field in `errors`, for example `errors.data`, `errors.template.data` or `errors.template.1.data`) |  ## 429 Too Many Requests | Description                                                                       | |-----------------------------------------------------------------------------------| | Per-second rate limit exceeded. Please slow down your requests.                   | | Per-minute rate limit exceeded. Please try again in a minute.                     | | Global per-second rate limit exceeded. Please slow down your requests.            | | Global per-minute rate limit exceeded. Please try again in a minute.              |  *  *  *  *  * 

API version: 4.0.40
Contact: support@pdfgeneratorapi.com
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package pdfgeneratorapi

import (
	"encoding/json"
)

// checks if the DocumentSignatures type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DocumentSignatures{}

// DocumentSignatures struct for DocumentSignatures
type DocumentSignatures struct {
	// The one-line answer, reduced from every signature worst case first. `unavailable` means signature validation is not enabled on this deployment — it says nothing about the document. 
	Status *string `json:"status,omitempty"`
	// The status in words, ready to display.
	StatusLabel *string `json:"status_label,omitempty"`
	// The document carries the certificate and revocation data needed to verify it after the signing certificates expire. 
	HasLongTermValidation *bool `json:"has_long_term_validation,omitempty"`
	// The last signature covers every byte, so nothing was appended after it.
	CoversWholeDocument *bool `json:"covers_whole_document,omitempty"`
	// Timestamp-only signatures, counted rather than listed: they are machinery, not people, and would double every signer. 
	DocumentTimestamps *int32 `json:"document_timestamps,omitempty"`
	// One entry per signature, excluding document timestamps.
	Signatures []DocumentSignature `json:"signatures,omitempty"`
}

// NewDocumentSignatures instantiates a new DocumentSignatures object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDocumentSignatures() *DocumentSignatures {
	this := DocumentSignatures{}
	return &this
}

// NewDocumentSignaturesWithDefaults instantiates a new DocumentSignatures object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDocumentSignaturesWithDefaults() *DocumentSignatures {
	this := DocumentSignatures{}
	return &this
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *DocumentSignatures) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *DocumentSignatures) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *DocumentSignatures) SetStatus(v string) {
	o.Status = &v
}

// GetStatusLabel returns the StatusLabel field value if set, zero value otherwise.
func (o *DocumentSignatures) GetStatusLabel() string {
	if o == nil || IsNil(o.StatusLabel) {
		var ret string
		return ret
	}
	return *o.StatusLabel
}

// GetStatusLabelOk returns a tuple with the StatusLabel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetStatusLabelOk() (*string, bool) {
	if o == nil || IsNil(o.StatusLabel) {
		return nil, false
	}
	return o.StatusLabel, true
}

// HasStatusLabel returns a boolean if a field has been set.
func (o *DocumentSignatures) HasStatusLabel() bool {
	if o != nil && !IsNil(o.StatusLabel) {
		return true
	}

	return false
}

// SetStatusLabel gets a reference to the given string and assigns it to the StatusLabel field.
func (o *DocumentSignatures) SetStatusLabel(v string) {
	o.StatusLabel = &v
}

// GetHasLongTermValidation returns the HasLongTermValidation field value if set, zero value otherwise.
func (o *DocumentSignatures) GetHasLongTermValidation() bool {
	if o == nil || IsNil(o.HasLongTermValidation) {
		var ret bool
		return ret
	}
	return *o.HasLongTermValidation
}

// GetHasLongTermValidationOk returns a tuple with the HasLongTermValidation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetHasLongTermValidationOk() (*bool, bool) {
	if o == nil || IsNil(o.HasLongTermValidation) {
		return nil, false
	}
	return o.HasLongTermValidation, true
}

// HasHasLongTermValidation returns a boolean if a field has been set.
func (o *DocumentSignatures) HasHasLongTermValidation() bool {
	if o != nil && !IsNil(o.HasLongTermValidation) {
		return true
	}

	return false
}

// SetHasLongTermValidation gets a reference to the given bool and assigns it to the HasLongTermValidation field.
func (o *DocumentSignatures) SetHasLongTermValidation(v bool) {
	o.HasLongTermValidation = &v
}

// GetCoversWholeDocument returns the CoversWholeDocument field value if set, zero value otherwise.
func (o *DocumentSignatures) GetCoversWholeDocument() bool {
	if o == nil || IsNil(o.CoversWholeDocument) {
		var ret bool
		return ret
	}
	return *o.CoversWholeDocument
}

// GetCoversWholeDocumentOk returns a tuple with the CoversWholeDocument field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetCoversWholeDocumentOk() (*bool, bool) {
	if o == nil || IsNil(o.CoversWholeDocument) {
		return nil, false
	}
	return o.CoversWholeDocument, true
}

// HasCoversWholeDocument returns a boolean if a field has been set.
func (o *DocumentSignatures) HasCoversWholeDocument() bool {
	if o != nil && !IsNil(o.CoversWholeDocument) {
		return true
	}

	return false
}

// SetCoversWholeDocument gets a reference to the given bool and assigns it to the CoversWholeDocument field.
func (o *DocumentSignatures) SetCoversWholeDocument(v bool) {
	o.CoversWholeDocument = &v
}

// GetDocumentTimestamps returns the DocumentTimestamps field value if set, zero value otherwise.
func (o *DocumentSignatures) GetDocumentTimestamps() int32 {
	if o == nil || IsNil(o.DocumentTimestamps) {
		var ret int32
		return ret
	}
	return *o.DocumentTimestamps
}

// GetDocumentTimestampsOk returns a tuple with the DocumentTimestamps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetDocumentTimestampsOk() (*int32, bool) {
	if o == nil || IsNil(o.DocumentTimestamps) {
		return nil, false
	}
	return o.DocumentTimestamps, true
}

// HasDocumentTimestamps returns a boolean if a field has been set.
func (o *DocumentSignatures) HasDocumentTimestamps() bool {
	if o != nil && !IsNil(o.DocumentTimestamps) {
		return true
	}

	return false
}

// SetDocumentTimestamps gets a reference to the given int32 and assigns it to the DocumentTimestamps field.
func (o *DocumentSignatures) SetDocumentTimestamps(v int32) {
	o.DocumentTimestamps = &v
}

// GetSignatures returns the Signatures field value if set, zero value otherwise.
func (o *DocumentSignatures) GetSignatures() []DocumentSignature {
	if o == nil || IsNil(o.Signatures) {
		var ret []DocumentSignature
		return ret
	}
	return o.Signatures
}

// GetSignaturesOk returns a tuple with the Signatures field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DocumentSignatures) GetSignaturesOk() ([]DocumentSignature, bool) {
	if o == nil || IsNil(o.Signatures) {
		return nil, false
	}
	return o.Signatures, true
}

// HasSignatures returns a boolean if a field has been set.
func (o *DocumentSignatures) HasSignatures() bool {
	if o != nil && !IsNil(o.Signatures) {
		return true
	}

	return false
}

// SetSignatures gets a reference to the given []DocumentSignature and assigns it to the Signatures field.
func (o *DocumentSignatures) SetSignatures(v []DocumentSignature) {
	o.Signatures = v
}

func (o DocumentSignatures) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DocumentSignatures) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.StatusLabel) {
		toSerialize["status_label"] = o.StatusLabel
	}
	if !IsNil(o.HasLongTermValidation) {
		toSerialize["has_long_term_validation"] = o.HasLongTermValidation
	}
	if !IsNil(o.CoversWholeDocument) {
		toSerialize["covers_whole_document"] = o.CoversWholeDocument
	}
	if !IsNil(o.DocumentTimestamps) {
		toSerialize["document_timestamps"] = o.DocumentTimestamps
	}
	if !IsNil(o.Signatures) {
		toSerialize["signatures"] = o.Signatures
	}
	return toSerialize, nil
}

type NullableDocumentSignatures struct {
	value *DocumentSignatures
	isSet bool
}

func (v NullableDocumentSignatures) Get() *DocumentSignatures {
	return v.value
}

func (v *NullableDocumentSignatures) Set(val *DocumentSignatures) {
	v.value = val
	v.isSet = true
}

func (v NullableDocumentSignatures) IsSet() bool {
	return v.isSet
}

func (v *NullableDocumentSignatures) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDocumentSignatures(val *DocumentSignatures) *NullableDocumentSignatures {
	return &NullableDocumentSignatures{value: val, isSet: true}
}

func (v NullableDocumentSignatures) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDocumentSignatures) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


