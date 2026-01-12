package def

import "encoding/json"

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

func (r Response[T]) Unmarshal(v interface{}) error {
	jsonData, err := json.Marshal(r.Data)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, v)
}

type ListResp[T any] struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data ListData[T] `json:"data"`
}
type ListData[T any] struct {
	Total int64 `json:"total"`
	Row   []T   `json:"row"`
}
