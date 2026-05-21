package postgres

import (
	"context"
	"encoding/json"
	"time"

	"mock/internal/domain/requestlog"
)

type requestLogRow struct {
	ID                 int64
	ApiDefinitionID    string
	Method             string
	Path               string
	RequestHeaders     string
	RequestQuery       string
	RequestBody        string
	ResponseStatusCode int
	ResponseHeaders    string
	ResponseBody       string
	CreatedAt          time.Time
}

func (r requestLogRow) entry() (requestlog.Entry, error) {
	entry := requestlog.Entry{
		ID:                 r.ID,
		ApiDefinitionID:    r.ApiDefinitionID,
		Method:             r.Method,
		Path:               r.Path,
		RequestHeaders:     map[string][]string{},
		RequestQuery:       map[string][]string{},
		RequestBody:        r.RequestBody,
		ResponseStatusCode: r.ResponseStatusCode,
		ResponseHeaders:    map[string]string{},
		ResponseBody:       r.ResponseBody,
		CreatedAt:          r.CreatedAt,
	}
	if err := json.Unmarshal([]byte(r.RequestHeaders), &entry.RequestHeaders); err != nil {
		return requestlog.Entry{}, err
	}
	if err := json.Unmarshal([]byte(r.RequestQuery), &entry.RequestQuery); err != nil {
		return requestlog.Entry{}, err
	}
	if err := json.Unmarshal([]byte(r.ResponseHeaders), &entry.ResponseHeaders); err != nil {
		return requestlog.Entry{}, err
	}
	return entry, nil
}

func (s *Storage) SaveRequestLog(ctx context.Context, entry requestlog.Entry) error {
	requestHeaders, err := json.Marshal(entry.RequestHeaders)
	if err != nil {
		return err
	}
	requestQuery, err := json.Marshal(entry.RequestQuery)
	if err != nil {
		return err
	}
	responseHeaders, err := json.Marshal(entry.ResponseHeaders)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(
		ctx,
		`
			INSERT INTO request_logs (
				api_definition_id,
				method,
				path,
				request_headers,
				request_query,
				request_body,
				response_status_code,
				response_headers,
				response_body
			) VALUES (?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, ?::jsonb, ?)
		`,
		entry.ApiDefinitionID,
		entry.Method,
		entry.Path,
		string(requestHeaders),
		string(requestQuery),
		entry.RequestBody,
		entry.ResponseStatusCode,
		string(responseHeaders),
		entry.ResponseBody,
	)
	return err
}

func (s *Storage) ListRequestLogs(ctx context.Context, apiDefinitionID string) ([]requestlog.Entry, error) {
	var rows []requestLogRow
	query := `
		SELECT
			id,
			api_definition_id,
			method,
			path,
			request_headers,
			request_query,
			request_body,
			response_status_code,
			response_headers,
			response_body,
			created_at
		FROM request_logs
	`
	var params []any
	if apiDefinitionID != "" {
		query += ` WHERE api_definition_id = ?`
		params = append(params, apiDefinitionID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT 200`

	if _, err := s.db.QueryContext(ctx, &rows, query, params...); err != nil {
		return nil, err
	}

	entries := make([]requestlog.Entry, 0, len(rows))
	for _, row := range rows {
		entry, err := row.entry()
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (s *Storage) DeleteRequestLogsBefore(ctx context.Context, cutoff time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM request_logs WHERE created_at < ?`, cutoff)
	return err
}
