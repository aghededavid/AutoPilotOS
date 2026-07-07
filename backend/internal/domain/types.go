package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// JSONMap is a custom type for storing arbitrary JSON data in PostgreSQL JSONB columns.
type JSONMap map[string]interface{}

// Value implements the driver.Valuer interface for database serialization.
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal(map[string]interface{}{})
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface for database deserialization.
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("domain: JSONMap.Scan received non-byte value")
	}
	return json.Unmarshal(bytes, j)
}

// JSONArray is a custom type for storing arbitrary JSON arrays in PostgreSQL JSONB columns.
type JSONArray []interface{}

// Value implements the driver.Valuer interface for database serialization.
func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal([]interface{}{})
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface for database deserialization.
func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONArray, 0)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("domain: JSONArray.Scan received non-byte value")
	}
	return json.Unmarshal(bytes, j)
}

// StringArray is a typed array for PostgreSQL text[] columns.
type StringArray []string

// Value implements the driver.Valuer interface.
func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return json.Marshal([]string{})
	}
	return json.Marshal(s)
}

// Scan implements the sql.Scanner interface.
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = make(StringArray, 0)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("domain: StringArray.Scan received non-byte value")
	}
	return json.Unmarshal(bytes, s)
}

// ListFilter provides common pagination and filtering parameters.
type ListFilter struct {
	Page     int    `json:"page" query:"page"`
	PageSize int    `json:"page_size" query:"page_size"`
	SortBy   string `json:"sort_by" query:"sort_by"`
	SortDir  string `json:"sort_dir" query:"sort_dir"`
	Search   string `json:"search" query:"search"`
	OrgID    string `json:"org_id" query:"org_id"`
}

// Offset returns the SQL offset based on page and page size.
func (f ListFilter) Offset() int {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	return (f.Page - 1) * f.PageSize
}

// Limit returns the page size with a sensible default.
func (f ListFilter) Limit() int {
	if f.PageSize < 1 {
		return 20
	}
	if f.PageSize > 100 {
		return 100
	}
	return f.PageSize
}

// PaginatedResult wraps any list response with pagination metadata.
type PaginatedResult[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}
