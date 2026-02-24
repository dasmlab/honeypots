package models

import "time"

type AttackEvent struct {
	Timestamp  time.Time `json:"timestamp"`
	IP         string    `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	AttackType string    `json:"attack_type"`
	Payload    string    `json:"payload"`
	Endpoint   string    `json:"endpoint"`
	Method     string    `json:"method"`
}

type DatabaseResponse struct {
	Database string        `json:"database"`
	Tables   []TableInfo   `json:"tables"`
	Rows     []interface{} `json:"rows,omitempty"`
	Message  string        `json:"message,omitempty"`
	Error    string        `json:"error,omitempty"`
}

type TableInfo struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	RowCount int     `json:"row_count"`
}

type AttackPattern struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Examples    []string `json:"examples"`
	Keywords    []string `json:"detection_keywords"`
}
