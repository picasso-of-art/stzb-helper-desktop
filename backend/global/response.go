package global

import "encoding/json"

// Response is the uniform envelope every bound method returns. Wails sends the
// return value as a JSON string; the frontend does JSON.parse(res) and checks
// res.code == 200.
//
// Recovered from runtime type metadata:
//
//	type Response struct {
//		Code    int         `json:"code"`
//		Message string      `json:"msg"`
//		Data    interface{} `json:"data"`
//	}
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"msg"`
	Data    interface{} `json:"data"`
}

// Success forces code=200 and a default message, then marshals.
// Mirrors stzbHelper/global.Response.Success (value receiver).
func (r Response) Success() string {
	r.Code = 200
	if r.Message == "" {
		r.Message = "ok"
	}
	b, err := json.Marshal(r)
	if err != nil {
		return `{"code":500,"msg":"marshal failed","data":null}`
	}
	return string(b)
}

// Error keeps the given code (defaulting to 500) and message.
// Mirrors stzbHelper/global.Response.Error.
func (r Response) Error() string {
	if r.Message == "" {
		r.Message = "error"
	}
	if r.Code == 0 {
		r.Code = 500
	}
	b, err := json.Marshal(r)
	if err != nil {
		return `{"code":500,"msg":"marshal failed","data":null}`
	}
	return string(b)
}
