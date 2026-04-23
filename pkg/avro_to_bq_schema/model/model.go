package model

type Schema []*FieldSchema

type FieldSchema struct {
	Name                   string         `json:"name,omitempty"`
	Type                   FieldType      `json:"type,omitempty"`
	Mode                   string         `json:"mode,omitempty"`
	Description            string         `json:"description,omitempty"`
	PolicyTags             *PolicyTagList `json:"policyTags,omitempty"`
	Schema                 Schema         `json:"fields,omitempty"`
	MaxLength              int64          `json:"maxLength,omitempty"`
	Precision              int64          `json:"precision,omitempty"`
	Scale                  int64          `json:"scale,omitempty"`
	DefaultValueExpression string         `json:"defaultValueExpression,omitempty"`
	Collation              string         `json:"collation,omitempty"`
}

type FieldType string

type PolicyTagList struct {
	Names []string `json:"names"`
}

const (
	StringFieldType     FieldType = "STRING"
	BytesFieldType      FieldType = "BYTES"
	IntegerFieldType    FieldType = "INTEGER"
	FloatFieldType      FieldType = "FLOAT"
	BooleanFieldType    FieldType = "BOOLEAN"
	TimestampFieldType  FieldType = "TIMESTAMP"
	RecordFieldType     FieldType = "RECORD"
	DateFieldType       FieldType = "DATE"
	TimeFieldType       FieldType = "TIME"
	DateTimeFieldType   FieldType = "DATETIME"
	NumericFieldType    FieldType = "NUMERIC"
	GeographyFieldType  FieldType = "GEOGRAPHY"
	BigNumericFieldType FieldType = "BIGNUMERIC"
	IntervalFieldType   FieldType = "INTERVAL"
	JSONFieldType       FieldType = "JSON"
	RangeFieldType      FieldType = "RANGE"
)
