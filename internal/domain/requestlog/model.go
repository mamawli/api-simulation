package requestlog

import "time"

type Entry struct {
	ID                 int64               `json:"id"`
	ApiDefinitionID    string              `json:"apiDefinitionId"`
	Method             string              `json:"method"`
	Path               string              `json:"path"`
	RequestHeaders     map[string][]string `json:"requestHeaders"`
	RequestQuery       map[string][]string `json:"requestQuery"`
	RequestBody        string              `json:"requestBody"`
	ResponseStatusCode int                 `json:"responseStatusCode"`
	ResponseHeaders    map[string]string   `json:"responseHeaders"`
	ResponseBody       string              `json:"responseBody"`
	CreatedAt          time.Time           `json:"createdAt"`
}
