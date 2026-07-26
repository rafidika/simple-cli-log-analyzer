package model

type LogAnalysisResult struct {
	TotalRequest   int `json:"total_request"`
	Successful     int `json:"successful"`
	ServerError    int `json:"server_error"`
	TotalBytesSent int `json:"total_bytes_sent"`
}

func (r *LogAnalysisResult) AddRequest(statusCode int, bytesSent int) {
	r.TotalRequest++
	if statusCode >= 200 && statusCode < 300 {
		r.Successful++
	} else if statusCode >= 500 && statusCode < 600 {
		r.ServerError++
	}
	r.TotalBytesSent += bytesSent
}
