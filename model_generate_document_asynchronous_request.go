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
	"bytes"
	"fmt"
)

// checks if the GenerateDocumentAsynchronousRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GenerateDocumentAsynchronousRequest{}

// GenerateDocumentAsynchronousRequest struct for GenerateDocumentAsynchronousRequest
type GenerateDocumentAsynchronousRequest struct {
	Template *TemplateParam `json:"template,omitempty"`
	Callback CallbackParam `json:"callback"`
	Format *FormatParam `json:"format,omitempty"`
	Output *AsyncOutputParam `json:"output,omitempty"`
	// Generated document name (optional)
	Name *string `json:"name,omitempty"`
	// When set to true the generation is not counted as merge (monthly usage), but a large PREVIEW stamp is added.
	Testing *bool `json:"testing,omitempty"`
	// Enables semantic document tagging. When enabled, a separate Make Accessible action is executed, which consumes additional credits. PDF output only; not applied when `testing` is true.
	MakeAccessible *bool `json:"make_accessible,omitempty"`
	// Seals the generated PDF with a digital signature (PAdES B-T) that carries a trusted RFC 3161 timestamp and your organization's name, so anyone can verify that the document has not changed since it was generated. The seal is applied last, after Make Accessible. Available for PDF documents only, and skipped in preview mode (`testing`). When enabled, a separate Sign document action is executed, which consumes additional credits. Requires the Simple Electronic Signature feature in your pricing plan, turned on in Document settings.
	Eseal NullableBool `json:"eseal,omitempty"`
	// When set to true, the PDF opens the print dialog when it is opened in a viewer.
	Print *bool `json:"print,omitempty"`
	// Number of label positions to leave empty at the start of the first sheet. Only applies to label templates.
	EmptyLabels *int32 `json:"empty_labels,omitempty"`
	// Files embedded into the generated PDF as attachments. Only PDF and XML files are accepted.
	Attachments []AttachmentsParamInner `json:"attachments,omitempty"`
	Metadata *MetadataParam `json:"metadata,omitempty"`
	DisplayMode NullableDisplayModeParam `json:"display_mode,omitempty"`
}

type _GenerateDocumentAsynchronousRequest GenerateDocumentAsynchronousRequest

// NewGenerateDocumentAsynchronousRequest instantiates a new GenerateDocumentAsynchronousRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGenerateDocumentAsynchronousRequest(callback CallbackParam) *GenerateDocumentAsynchronousRequest {
	this := GenerateDocumentAsynchronousRequest{}
	this.Callback = callback
	var format FormatParam = FORMATPARAM_PDF
	this.Format = &format
	var output AsyncOutputParam = ASYNCOUTPUTPARAM_BASE64
	this.Output = &output
	var name string = ""
	this.Name = &name
	var testing bool = false
	this.Testing = &testing
	var makeAccessible bool = false
	this.MakeAccessible = &makeAccessible
	var eseal bool = false
	this.Eseal = *NewNullableBool(&eseal)
	var print bool = false
	this.Print = &print
	var emptyLabels int32 = 0
	this.EmptyLabels = &emptyLabels
	return &this
}

// NewGenerateDocumentAsynchronousRequestWithDefaults instantiates a new GenerateDocumentAsynchronousRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGenerateDocumentAsynchronousRequestWithDefaults() *GenerateDocumentAsynchronousRequest {
	this := GenerateDocumentAsynchronousRequest{}
	var format FormatParam = FORMATPARAM_PDF
	this.Format = &format
	var output AsyncOutputParam = ASYNCOUTPUTPARAM_BASE64
	this.Output = &output
	var name string = ""
	this.Name = &name
	var testing bool = false
	this.Testing = &testing
	var makeAccessible bool = false
	this.MakeAccessible = &makeAccessible
	var eseal bool = false
	this.Eseal = *NewNullableBool(&eseal)
	var print bool = false
	this.Print = &print
	var emptyLabels int32 = 0
	this.EmptyLabels = &emptyLabels
	return &this
}

// GetTemplate returns the Template field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetTemplate() TemplateParam {
	if o == nil || IsNil(o.Template) {
		var ret TemplateParam
		return ret
	}
	return *o.Template
}

// GetTemplateOk returns a tuple with the Template field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetTemplateOk() (*TemplateParam, bool) {
	if o == nil || IsNil(o.Template) {
		return nil, false
	}
	return o.Template, true
}

// HasTemplate returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasTemplate() bool {
	if o != nil && !IsNil(o.Template) {
		return true
	}

	return false
}

// SetTemplate gets a reference to the given TemplateParam and assigns it to the Template field.
func (o *GenerateDocumentAsynchronousRequest) SetTemplate(v TemplateParam) {
	o.Template = &v
}

// GetCallback returns the Callback field value
func (o *GenerateDocumentAsynchronousRequest) GetCallback() CallbackParam {
	if o == nil {
		var ret CallbackParam
		return ret
	}

	return o.Callback
}

// GetCallbackOk returns a tuple with the Callback field value
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetCallbackOk() (*CallbackParam, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Callback, true
}

// SetCallback sets field value
func (o *GenerateDocumentAsynchronousRequest) SetCallback(v CallbackParam) {
	o.Callback = v
}

// GetFormat returns the Format field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetFormat() FormatParam {
	if o == nil || IsNil(o.Format) {
		var ret FormatParam
		return ret
	}
	return *o.Format
}

// GetFormatOk returns a tuple with the Format field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetFormatOk() (*FormatParam, bool) {
	if o == nil || IsNil(o.Format) {
		return nil, false
	}
	return o.Format, true
}

// HasFormat returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasFormat() bool {
	if o != nil && !IsNil(o.Format) {
		return true
	}

	return false
}

// SetFormat gets a reference to the given FormatParam and assigns it to the Format field.
func (o *GenerateDocumentAsynchronousRequest) SetFormat(v FormatParam) {
	o.Format = &v
}

// GetOutput returns the Output field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetOutput() AsyncOutputParam {
	if o == nil || IsNil(o.Output) {
		var ret AsyncOutputParam
		return ret
	}
	return *o.Output
}

// GetOutputOk returns a tuple with the Output field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetOutputOk() (*AsyncOutputParam, bool) {
	if o == nil || IsNil(o.Output) {
		return nil, false
	}
	return o.Output, true
}

// HasOutput returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasOutput() bool {
	if o != nil && !IsNil(o.Output) {
		return true
	}

	return false
}

// SetOutput gets a reference to the given AsyncOutputParam and assigns it to the Output field.
func (o *GenerateDocumentAsynchronousRequest) SetOutput(v AsyncOutputParam) {
	o.Output = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *GenerateDocumentAsynchronousRequest) SetName(v string) {
	o.Name = &v
}

// GetTesting returns the Testing field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetTesting() bool {
	if o == nil || IsNil(o.Testing) {
		var ret bool
		return ret
	}
	return *o.Testing
}

// GetTestingOk returns a tuple with the Testing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetTestingOk() (*bool, bool) {
	if o == nil || IsNil(o.Testing) {
		return nil, false
	}
	return o.Testing, true
}

// HasTesting returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasTesting() bool {
	if o != nil && !IsNil(o.Testing) {
		return true
	}

	return false
}

// SetTesting gets a reference to the given bool and assigns it to the Testing field.
func (o *GenerateDocumentAsynchronousRequest) SetTesting(v bool) {
	o.Testing = &v
}

// GetMakeAccessible returns the MakeAccessible field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetMakeAccessible() bool {
	if o == nil || IsNil(o.MakeAccessible) {
		var ret bool
		return ret
	}
	return *o.MakeAccessible
}

// GetMakeAccessibleOk returns a tuple with the MakeAccessible field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetMakeAccessibleOk() (*bool, bool) {
	if o == nil || IsNil(o.MakeAccessible) {
		return nil, false
	}
	return o.MakeAccessible, true
}

// HasMakeAccessible returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasMakeAccessible() bool {
	if o != nil && !IsNil(o.MakeAccessible) {
		return true
	}

	return false
}

// SetMakeAccessible gets a reference to the given bool and assigns it to the MakeAccessible field.
func (o *GenerateDocumentAsynchronousRequest) SetMakeAccessible(v bool) {
	o.MakeAccessible = &v
}

// GetEseal returns the Eseal field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *GenerateDocumentAsynchronousRequest) GetEseal() bool {
	if o == nil || IsNil(o.Eseal.Get()) {
		var ret bool
		return ret
	}
	return *o.Eseal.Get()
}

// GetEsealOk returns a tuple with the Eseal field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *GenerateDocumentAsynchronousRequest) GetEsealOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Eseal.Get(), o.Eseal.IsSet()
}

// HasEseal returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasEseal() bool {
	if o != nil && o.Eseal.IsSet() {
		return true
	}

	return false
}

// SetEseal gets a reference to the given NullableBool and assigns it to the Eseal field.
func (o *GenerateDocumentAsynchronousRequest) SetEseal(v bool) {
	o.Eseal.Set(&v)
}
// SetEsealNil sets the value for Eseal to be an explicit nil
func (o *GenerateDocumentAsynchronousRequest) SetEsealNil() {
	o.Eseal.Set(nil)
}

// UnsetEseal ensures that no value is present for Eseal, not even an explicit nil
func (o *GenerateDocumentAsynchronousRequest) UnsetEseal() {
	o.Eseal.Unset()
}

// GetPrint returns the Print field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetPrint() bool {
	if o == nil || IsNil(o.Print) {
		var ret bool
		return ret
	}
	return *o.Print
}

// GetPrintOk returns a tuple with the Print field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetPrintOk() (*bool, bool) {
	if o == nil || IsNil(o.Print) {
		return nil, false
	}
	return o.Print, true
}

// HasPrint returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasPrint() bool {
	if o != nil && !IsNil(o.Print) {
		return true
	}

	return false
}

// SetPrint gets a reference to the given bool and assigns it to the Print field.
func (o *GenerateDocumentAsynchronousRequest) SetPrint(v bool) {
	o.Print = &v
}

// GetEmptyLabels returns the EmptyLabels field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetEmptyLabels() int32 {
	if o == nil || IsNil(o.EmptyLabels) {
		var ret int32
		return ret
	}
	return *o.EmptyLabels
}

// GetEmptyLabelsOk returns a tuple with the EmptyLabels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetEmptyLabelsOk() (*int32, bool) {
	if o == nil || IsNil(o.EmptyLabels) {
		return nil, false
	}
	return o.EmptyLabels, true
}

// HasEmptyLabels returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasEmptyLabels() bool {
	if o != nil && !IsNil(o.EmptyLabels) {
		return true
	}

	return false
}

// SetEmptyLabels gets a reference to the given int32 and assigns it to the EmptyLabels field.
func (o *GenerateDocumentAsynchronousRequest) SetEmptyLabels(v int32) {
	o.EmptyLabels = &v
}

// GetAttachments returns the Attachments field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetAttachments() []AttachmentsParamInner {
	if o == nil || IsNil(o.Attachments) {
		var ret []AttachmentsParamInner
		return ret
	}
	return o.Attachments
}

// GetAttachmentsOk returns a tuple with the Attachments field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetAttachmentsOk() ([]AttachmentsParamInner, bool) {
	if o == nil || IsNil(o.Attachments) {
		return nil, false
	}
	return o.Attachments, true
}

// HasAttachments returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasAttachments() bool {
	if o != nil && !IsNil(o.Attachments) {
		return true
	}

	return false
}

// SetAttachments gets a reference to the given []AttachmentsParamInner and assigns it to the Attachments field.
func (o *GenerateDocumentAsynchronousRequest) SetAttachments(v []AttachmentsParamInner) {
	o.Attachments = v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *GenerateDocumentAsynchronousRequest) GetMetadata() MetadataParam {
	if o == nil || IsNil(o.Metadata) {
		var ret MetadataParam
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GenerateDocumentAsynchronousRequest) GetMetadataOk() (*MetadataParam, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given MetadataParam and assigns it to the Metadata field.
func (o *GenerateDocumentAsynchronousRequest) SetMetadata(v MetadataParam) {
	o.Metadata = &v
}

// GetDisplayMode returns the DisplayMode field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *GenerateDocumentAsynchronousRequest) GetDisplayMode() DisplayModeParam {
	if o == nil || IsNil(o.DisplayMode.Get()) {
		var ret DisplayModeParam
		return ret
	}
	return *o.DisplayMode.Get()
}

// GetDisplayModeOk returns a tuple with the DisplayMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *GenerateDocumentAsynchronousRequest) GetDisplayModeOk() (*DisplayModeParam, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayMode.Get(), o.DisplayMode.IsSet()
}

// HasDisplayMode returns a boolean if a field has been set.
func (o *GenerateDocumentAsynchronousRequest) HasDisplayMode() bool {
	if o != nil && o.DisplayMode.IsSet() {
		return true
	}

	return false
}

// SetDisplayMode gets a reference to the given NullableDisplayModeParam and assigns it to the DisplayMode field.
func (o *GenerateDocumentAsynchronousRequest) SetDisplayMode(v DisplayModeParam) {
	o.DisplayMode.Set(&v)
}
// SetDisplayModeNil sets the value for DisplayMode to be an explicit nil
func (o *GenerateDocumentAsynchronousRequest) SetDisplayModeNil() {
	o.DisplayMode.Set(nil)
}

// UnsetDisplayMode ensures that no value is present for DisplayMode, not even an explicit nil
func (o *GenerateDocumentAsynchronousRequest) UnsetDisplayMode() {
	o.DisplayMode.Unset()
}

func (o GenerateDocumentAsynchronousRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GenerateDocumentAsynchronousRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Template) {
		toSerialize["template"] = o.Template
	}
	toSerialize["callback"] = o.Callback
	if !IsNil(o.Format) {
		toSerialize["format"] = o.Format
	}
	if !IsNil(o.Output) {
		toSerialize["output"] = o.Output
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Testing) {
		toSerialize["testing"] = o.Testing
	}
	if !IsNil(o.MakeAccessible) {
		toSerialize["make_accessible"] = o.MakeAccessible
	}
	if o.Eseal.IsSet() {
		toSerialize["eseal"] = o.Eseal.Get()
	}
	if !IsNil(o.Print) {
		toSerialize["print"] = o.Print
	}
	if !IsNil(o.EmptyLabels) {
		toSerialize["empty_labels"] = o.EmptyLabels
	}
	if !IsNil(o.Attachments) {
		toSerialize["attachments"] = o.Attachments
	}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if o.DisplayMode.IsSet() {
		toSerialize["display_mode"] = o.DisplayMode.Get()
	}
	return toSerialize, nil
}

func (o *GenerateDocumentAsynchronousRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"callback",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err;
	}

	for _, requiredProperty := range(requiredProperties) {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varGenerateDocumentAsynchronousRequest := _GenerateDocumentAsynchronousRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varGenerateDocumentAsynchronousRequest)

	if err != nil {
		return err
	}

	*o = GenerateDocumentAsynchronousRequest(varGenerateDocumentAsynchronousRequest)

	return err
}

type NullableGenerateDocumentAsynchronousRequest struct {
	value *GenerateDocumentAsynchronousRequest
	isSet bool
}

func (v NullableGenerateDocumentAsynchronousRequest) Get() *GenerateDocumentAsynchronousRequest {
	return v.value
}

func (v *NullableGenerateDocumentAsynchronousRequest) Set(val *GenerateDocumentAsynchronousRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableGenerateDocumentAsynchronousRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableGenerateDocumentAsynchronousRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGenerateDocumentAsynchronousRequest(val *GenerateDocumentAsynchronousRequest) *NullableGenerateDocumentAsynchronousRequest {
	return &NullableGenerateDocumentAsynchronousRequest{value: val, isSet: true}
}

func (v NullableGenerateDocumentAsynchronousRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGenerateDocumentAsynchronousRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


