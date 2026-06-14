package response

type Response struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
}

func OK(data interface{}) Response {
    return Response{Success: true, Data: data}
}

func Message(msg string) Response {
    return Response{Success: true, Message: msg}
}

func Error(err string) Response {
    return Response{Success: false, Error: err}
}