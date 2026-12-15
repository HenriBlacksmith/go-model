package models

type ValidationError struct {
	Detail  string `json:"detail"`
	Pointer string `json:"pointer"`
}

type ProblemResponse struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Detail   string            `json:"detail,omitempty"`
	Status   int               `json:"status"`
	Instance string            `json:"instance,omitempty"`
	Errors   []ValidationError `json:"errors,omitempty"`
}
