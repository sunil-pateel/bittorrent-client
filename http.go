package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type HTTP_METHOD int

const (
	HTTP_OPTIONS HTTP_METHOD = iota + 1
	HTTP_GET
	HTTP_HEAD
	HTTP_POST
	HTTP_PUT
	HTTP_DELETE
	HTTP_TRACE
	HTTP_CONNECT
)

var method_strings = map[HTTP_METHOD]string{
	HTTP_OPTIONS: "OPTIONS",
	HTTP_GET:     "GET",
	HTTP_HEAD:    "HEAD",
	HTTP_POST:    "POST",
	HTTP_PUT:     "PUT",
	HTTP_DELETE:  "DELETE",
	HTTP_TRACE:   "TRACE",
	HTTP_CONNECT: "CONNECT",
}

type HTTP_STATUS_CODE int

const (
	HTTP_SC_Continue                      HTTP_STATUS_CODE = 100
	HTTP_SC_SWITCHING_PROTOCOLS                            = 101
	HTTP_SC_OK                                             = 200
	HTTP_SC_Created                                        = 201
	HTTP_SC_Accepted                                       = 202
	HTTP_SC_NON_AUTHORITATIVE_INFORMATION                  = 203
	HTTP_SC_NO_CONTENT                                     = 204
	HTTP_SC_RESET_CONTENT                                  = 205
	HTTP_SC_PARTIAL_CONTENT                                = 206
	HTTP_SC_MULTIPLE_CHOICES                               = 300
	HTTP_SC_MOVED_PERMANENTLY                              = 301
	HTTP_SC_Found                                          = 302
	HTTP_SC_SEE_OTHER                                      = 303
	HTTP_SC_NOT_MODIFIED                                   = 304
	HTTP_SC_USE_PROXY                                      = 305
	HTTP_SC_TEMPORARY_REDIRECT                             = 307
	HTTP_SC_BAD_REQUEST                                    = 400
	HTTP_SC_Unauthorized                                   = 401
	HTTP_SC_PAYMENT_REQUIRED
	HTTP_SC_Forbidden                    = 403
	HTTP_SC_NOT_FOUND                    = 404
	HTTP_SC_METHOD_NOT_ALLOWED           = 405
	HTTP_SC_NOT_ACCEPTABLE               = 406
	HTTP_PROXY_AUTHENTICATION_REQUIRED   = 407
	HTTP_REQUEST_TIME_OUT                = 408
	HTTP_CONFLICT                        = 409
	HTTP_GONE                            = 410
	HTTP_LENGTH_REQUIRED                 = 411
	HTTP_PRECONDITION_FAILED             = 412
	HTTP_REQUEST_ENTITY_TOO_LARGE        = 413
	HTTP_REQUEST_URI_TOO_LARGE           = 414
	HTTP_UNSUPPORTED_MEDIA_TYPE          = 415
	HTTP_REQUESTED_RANGE_NOT_SATISFIABLE = 416
	HTTP_EXPECTATION_FAILED              = 417
	HTTP_INTERNAL_SERVER_ERROR           = 500
	HTTP_NOT_IMPLEMENTED                 = 501
	HTTP_BAD_GATEWAY                     = 502
	HTTP_SERVICE_UNAVAILABLE             = 503
	HTTP_GATEWAY_TIME_OUT                = 504
	HTTP_HTTP_VERSION_NOT_SUPPORTED      = 505
)

type HTTPRequestHeader struct {
	requestURI string
	method     HTTP_METHOD

	version        string
	requestHeaders map[string]string
	generalHeaders map[string]string
	entityHeaders  map[string]string
}

type HTTPResponseHeader struct {
	statusCode   HTTP_STATUS_CODE
	reasonPhrase string

	version         string
	responseHeaders map[string]string
	generalHeaders  map[string]string
	entityHeaders   map[string]string
}

type HTTPRequest struct {
	header HTTPRequestHeader
	body   []byte
}

type HTTPResponse struct {
	header HTTPResponseHeader
	body   []byte
}

func parseURL(URL string) (string, map[string]string, error) {
	parts := strings.Split(URL, "?")

	paramMap, err := queryParams(parts[1])
	if err != nil {
		return "", nil, err
	}
	return parts[0], paramMap, nil
}

func queryParams(query string) (map[string]string, error) {
	// parse the query string and return a map of key-value pairs
	// this is a placeholder for the actual parsing logic

	pairs := strings.Split(query, "&")
	result := make(map[string]string)

	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			key, err := url.QueryUnescape(parts[0])
			if err != nil {
				return nil, err
			}
			key = strings.ReplaceAll(key, "+", "%20")
			val, err := url.QueryUnescape(parts[0])
			if err != nil {
				return nil, err
			}
			val = strings.ReplaceAll(val, "+", "%20")
			result[parts[0]] = parts[1]
		}
	}

	return result, nil
}

func serializeQueryParams(URL string, queryParams map[string]string) string {
	s := ""
	s += URL
	fmt.Println("\nserializing query params...")
	if len(queryParams) != 0 {
		s += "?"
		first := true
		for key, value := range queryParams {
			if !first {
				s += "&"
			} else {
				first = false
			}
			keyEscaped := url.QueryEscape(key)
			valueEscaped := url.QueryEscape(value)
			param := strings.ReplaceAll(keyEscaped, "+", "%20") + "=" + strings.ReplaceAll(valueEscaped, "+", "%20")
			fmt.Println(param)
			s += param
		}
	}
	fmt.Println()

	return s
}

// assumes we can take any type of response ("accept: */*").
// Can be tweaked later
func RequestGET(URL string, queryParams map[string]string, host string) HTTPRequest {
	res := MakeHttpRequestRaw(HTTP_GET, serializeQueryParams(URL, queryParams), host, nil)
	res.header.requestHeaders["Accept"] = "*/*"
	return res
}

func MakeHttpResponseRaw(statusCode HTTP_STATUS_CODE, reasonPhrase string, body []byte) HTTPResponse {
	// create a new HTTPResponse
	// this is a placeholder for the actual serialization logic
	return HTTPResponse{
		header: HTTPResponseHeader{
			statusCode:   statusCode,
			reasonPhrase: reasonPhrase,
			version:      "HTTP/1.1",
		},
		body: body,
	}
}

func MakeHttpRequestRaw(method HTTP_METHOD, URI string, host string, body []byte) HTTPRequest {
	// serialize the torrent file
	// this is a placeholder for the actual serialization logic
	return HTTPRequest{
		header: HTTPRequestHeader{
			method:     method,
			requestURI: URI,
			version:    "HTTP/1.1",
			requestHeaders: map[string]string{
				"Host": host,
			},
		},
		body: body,
	}
}

func SerializeRequest(request HTTPRequest) (string, error) {
	res, err := serializeRequestHeader(request.header)
	if err != nil {
		return "", err
	}

	if request.body != nil && len(request.body) > 0 {
		request.header.requestHeaders["Content-Length"] = strconv.Itoa(len(request.body))
	}

	return res, nil
}

func serializeRequestHeader(header HTTPRequestHeader) (string, error) {
	// serialize the request header
	// this is a placeholder for the actual serialization logic

	res := method_strings[header.method] + " " + header.requestURI + " " + header.version + "\r\n"
	set := 0
	if header.requestHeaders != nil && len(header.requestHeaders) > 0 {
		set += 1
		for key, value := range header.requestHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	if header.generalHeaders != nil && len(header.generalHeaders) > 0 {
		set += 1
		for key, value := range header.generalHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	if header.entityHeaders != nil && len(header.entityHeaders) > 0 {
		set += 1
		for key, value := range header.entityHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	res += "\r\n"
	return res, nil
}

// errors if trying to parse non HTTP/1.1
func ParseRequest(req string) (HTTPRequest, error) {
	ret := HTTPRequest{}

	messageParts := strings.Split(req, "\r\n\r\n")

	// --- header ---
	parts := strings.Split(messageParts[0], "\r\n")
	requestLine := parts[0]
	requestLineParts := strings.Split(requestLine, " ")
	method := HTTP_GET

	// check version
	if requestLineParts[2] != "HTTP/1.1" {
		return HTTPRequest{}, fmt.Errorf("Not HTTP/1.1 response\n")
	}

	// find HTTP method
	for i, val := range method_strings {
		if val == requestLineParts[0] {
			method = i
			break
		}
	}

	headerMap := map[string]string{}

	// read request headers (strictly should have some validation, ignored here)
	for k := 1; k < len(parts); k++ {
		kvp := strings.Split(parts[k], ": ")
		key, value := kvp[0], kvp[1]
		headerMap[key] = value
	}

	ret.header = HTTPRequestHeader{
		method:         method,
		requestURI:     requestLineParts[1],
		requestHeaders: headerMap,
	}

	// --- body ---
	// no validation for now
	// should also read the Content-Length header from above
	ret.body = make([]byte, len(messageParts[1]))
	copy(ret.body, messageParts[1])

	return ret, nil
}

func SerializeReponse(response HTTPResponse) (string, error) {
	res, err := serializeResponseHeader(response.header)
	if err != nil {
		return "", err
	}

	if response.body != nil && len(response.body) > 0 {
		response.header.responseHeaders["Content-Length"] = strconv.Itoa(len(response.body))
	}

	res += string(response.body)

	return res, nil
}

// errors if trying to parse non HTTP/1.1
func ParseResponse(req string) (HTTPResponse, error) {
	ret := HTTPResponse{}

	messageParts := strings.Split(req, "\r\n\r\n")

	// --- header ---
	// status line
	parts := strings.Split(messageParts[0], "\r\n")
	statusLine := parts[0]
	statusLineParts := strings.SplitN(statusLine, " ", 3) // last part (reasonPhrase) can have spaces so we split 2 space-delimited parts and the remainder (reasonPhrase)

	statusCode, err := strconv.Atoi(statusLineParts[1])
	if err != nil || statusCode < 100 || statusCode > 599 {
		return HTTPResponse{}, fmt.Errorf("Unable to parse status code as int between 100 and 599\n")
	}

	// check version
	if statusLineParts[0] != "HTTP/1.1" {
		return HTTPResponse{}, fmt.Errorf("Not HTTP/1.1 response\n")
	}

	headerMap := map[string]string{}

	// read response headers (strictly should have some validation, ignored here)
	for k := 1; k < len(parts); k++ {
		kvp := strings.Split(parts[k], ": ")
		key, value := kvp[0], kvp[1]
		headerMap[key] = value
	}

	ret.header = HTTPResponseHeader{
		statusCode:      HTTP_STATUS_CODE(statusCode),
		reasonPhrase:    statusLineParts[2],
		responseHeaders: headerMap,
		version:         "HTTP/1.1",
	}

	// --- body ---
	// no validation for now
	// should also read the Content-Length header from above
	ret.body = make([]byte, len(messageParts[1]))
	copy(ret.body, messageParts[1])

	return ret, nil
}

func serializeResponseHeader(header HTTPResponseHeader) (string, error) {
	// serialize the status-line
	res := header.version + " " + strconv.Itoa(int(header.statusCode)) + " " + header.reasonPhrase + "\r\n"
	set := 0

	// serialize the 3 header sets
	// technically should have validation here for header
	// types being selected from a "valid list" from the RFC
	if header.responseHeaders != nil && len(header.responseHeaders) > 0 {
		set += 1
		for key, value := range header.responseHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	if header.generalHeaders != nil && len(header.generalHeaders) > 0 {
		set += 1
		for key, value := range header.generalHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	if header.entityHeaders != nil && len(header.entityHeaders) > 0 {
		set += 1
		for key, value := range header.entityHeaders {
			res += key + ": " + value + "\r\n"
		}
	}

	res += "\r\n"
	return res, nil
}
