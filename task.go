package main

import (
    "database/sql/driver"
    "encoding/json"
    "fmt"
)

// StringSlice is a custom type that stores a slice of strings as JSON in the DB.
type StringSlice []string

// Value implements the driver.Valuer interface, converting the slice to JSON bytes.
func (s StringSlice) Value() (driver.Value, error) {
    return json.Marshal(s)
}

// Scan implements the sql.Scanner interface, decoding JSON back into the slice.
func (s *StringSlice) Scan(value interface{}) error {
    if value == nil {
        *s = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("cannot scan type %T into StringSlice", value)
    }
    return json.Unmarshal(bytes, s)
}

// AlarmTask represents a programming task (mirrors Android entity).
type AlarmTask struct {
    ID            string      `gorm:"primaryKey" json:"id"`
    Quest         string      `json:"quest"`
    Code          string      `json:"code"`
    ChoiceOptions StringSlice `gorm:"type:json" json:"choiceOptions"`
    RightAnswer   int         `json:"rightAnswer"`
    Language      string      `json:"language"`
    Complexity    int         `json:"complexity"`
}
