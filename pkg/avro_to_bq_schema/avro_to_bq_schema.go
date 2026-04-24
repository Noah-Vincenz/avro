package main

import (
	"encoding/json"
	"fmt"
	"github.com/Noah-Vincenz/avro/pkg/avro_to_bq_schema/model"
	"os"
	"strings"
)

var exit = os.Exit

// inspiration from https://github.com/go-syar/avro-schema-bq/tree/main and corrected to work with our existing nested schema definitions
func main() {
	schemaFilePath, err := getSchemaFilePathFromArgs()
	if err != nil {
		fmt.Println("Failed to get schema file path from args:", err)
		exit(1)
	}
	avroSchemaName, jsonData, err := AvroToBq(schemaFilePath)
	if err != nil {
		fmt.Println("Failed to convert avro to BQ:", err)
		exit(1)
	}
	outputFilePath := "generated-json/"
	// create the directory if it doesn't exist
	if _, errDir := os.Stat(outputFilePath); os.IsNotExist(errDir) {
		errMkDir := os.MkdirAll(outputFilePath, 0755)
		if errMkDir != nil {
			fmt.Println("Error creating output directory:", errMkDir)
			exit(1)
		}
	}

	err = os.WriteFile(outputFilePath+avroSchemaName+".json", jsonData, 0644)
	if err != nil {
		fmt.Println("Error writing JSON data to file:", err)
		exit(1)
	}
	fmt.Printf("Successfully generated BigQuery schema: %s%s.json\n", outputFilePath, avroSchemaName)
}

func getSchemaFilePathFromArgs() (string, error) {
	if len(os.Args) < 3 {
		return "", fmt.Errorf("Please provide a 'file' argument; Example execution: 'make generate-bigquery file=pkg/schemas/ecommerce/order/order.avsc'")
	}
	return os.Args[2], nil
}

func AvroToBq(schemaFilePath string) (string, []byte, error) {
	avroSchemaContent, err := os.ReadFile(schemaFilePath)
	if err != nil {
		return "", nil, fmt.Errorf("error reading Avro schema file '%s': %w", schemaFilePath, err)
	}
	var avroSchema map[string]interface{}
	err = json.Unmarshal(avroSchemaContent, &avroSchema)
	if err != nil {
		return "", nil, fmt.Errorf("error parsing Avro schema from JSON in '%s': %w", schemaFilePath, err)
	}

	bqFields, err := convertAvroToBigQuery(avroSchema)
	if err != nil {
		return "", nil, fmt.Errorf("error converting Avro schema to BigQuery: %w", err)
	}

	jsonData, err := json.MarshalIndent(bqFields, "", "  ")
	if err != nil {
		return "", nil, fmt.Errorf("error marshaling BigQuery schema to JSON: %w", err)
	}

	avroSchemaName, nameOk := avroSchema["name"].(string)
	if !nameOk {
		return "", nil, fmt.Errorf("invalid Avro schema: 'name' attribute is missing or not a string")
	}
	return avroSchemaName, jsonData, nil
}

func checkPrecisionScale(fieldType map[string]interface{}) (int64, int64, bool) {
	if logicalType, ltOk := fieldType["logicalType"].(string); ltOk && logicalType == "decimal" {
		precisionValue, pvOk := fieldType["precision"].(float64)
		if !pvOk {
			return 0, 0, false
		}
		scale, sOk := fieldType["scale"].(float64)
		if !sOk {
			return int64(precisionValue), 0, true
		}
		return int64(precisionValue), int64(scale), true
	}
	return 0, 0, false
}

func convertAvroToBigQuery(avroSchema map[string]interface{}) ([]*model.FieldSchema, error) {
	var fields []*model.FieldSchema

	avroFields, ok := avroSchema["fields"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid Avro schema: 'fields' attribute is missing or not an array")
	}

	for _, avroField := range avroFields {
		avroFieldMap, ok := avroField.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid avro schema field [%v]: expected a map", avroField)
		}

		optionalDescription, _ := avroFieldMap["doc"].(string)
		optionalMode, _ := avroFieldMap["mode"].(string) // Custom Avro "mode" hint
		fieldName, nameOk := avroFieldMap["name"].(string)
		if !nameOk {
			return nil, fmt.Errorf("could not retrieve 'name' field as string from [%v]", avroFieldMap)
		}

		var parsedPolicyTags *model.PolicyTagList
		if policyTagsVal, policyTagsExist := avroFieldMap["bqPolicyTags"]; policyTagsExist {
			if policyTagsMap, isMap := policyTagsVal.(map[string]interface{}); isMap {
				if namesVal, namesExist := policyTagsMap["names"]; namesExist {
					if namesListInterfaces, isList := namesVal.([]interface{}); isList {
						var tagNames []string
						for _, nameInterface := range namesListInterfaces {
							if nameStr, isString := nameInterface.(string); isString {
								tagNames = append(tagNames, nameStr)
							}
						}
						if len(tagNames) > 0 {
							parsedPolicyTags = &model.PolicyTagList{Names: tagNames}
						}
					}
				}
			}
		}

		avroFieldTypeData := avroFieldMap["type"] // Get the type data once

		switch fieldTypeActual := avroFieldTypeData.(type) {
		case []interface{}:
			unionFieldTypes := fieldTypeActual

			mode := "REQUIRED" // Default for elements unless 'null' is present or optionalMode overrides
			if strings.ToUpper(optionalMode) == "NULLABLE" {
				mode = "NULLABLE"
			}
			// Scan for "null" to ensure mode is NULLABLE for the field if "null" is in union
			hasNullInUnion := false
			for _, unionFieldType := range unionFieldTypes {
				if s, isStr := unionFieldType.(string); isStr && s == "null" {
					hasNullInUnion = true
					break
				}
			}
			if hasNullInUnion {
				mode = "NULLABLE"
			}

			for _, avroUnionElement := range unionFieldTypes {
				var newField *model.FieldSchema

				switch element := avroUnionElement.(type) {
				case map[string]interface{}: // Complex type within union
					elementMode := mode // Use the mode determined for the union
					precision := int64(0)
					scale := int64(0)
					elementTypeName, _ := element["type"].(string)

					if elementTypeName == "bytes" {
						precision, scale, _ = checkPrecisionScale(element)
					}
					if elementTypeName == "array" || elementTypeName == "map" {
						elementMode = "REPEATED" // This overrides NULLABLE/REQUIRED for this specific part
					}

					bqFieldType, bqFieldSchema, err := convertAvroTypeToBigQuery(element)
					if err != nil {
						return nil, fmt.Errorf("error converting complex type in union for field '%s': %w", fieldName, err)
					}
					newField = &model.FieldSchema{
						Name:        fieldName,
						Type:        bqFieldType,
						Schema:      bqFieldSchema,
						Description: optionalDescription,
						Mode:        elementMode,
						Precision:   precision,
						Scale:       scale,
						PolicyTags:  parsedPolicyTags,
					}
					fields = append(fields, newField)

				case string:
					if element == "null" {
						// 'mode' is already set to NULLABLE if null is present in the union.
						continue // Skip creating a field just for "null"
					} else {
						bqFieldType, err := convertAvroStringTypeToBigQuery(element)
						if err != nil {
							return nil, fmt.Errorf("invalid Avro schema field type '%s' in union for field '%s': %w", element, fieldName, err)
						}
						newField = &model.FieldSchema{
							Name:        fieldName,
							Type:        bqFieldType,
							Description: optionalDescription,
							Mode:        mode,
							PolicyTags:  parsedPolicyTags,
						}
						fields = append(fields, newField)
					}
				}
			}

		case string: // Simple type string (e.g. "long", "string") or inline "record"
			fieldTypeString := fieldTypeActual
			var bqFieldSchema model.Schema // Corresponds to "fields" in model.FieldSchema JSON
			var bqFieldType model.FieldType
			var err error
			precision := int64(0)
			scale := int64(0)

			if _, hasLogicalType := avroFieldMap["logicalType"]; hasLogicalType &&
				(fieldTypeString == "long" || fieldTypeString == "int" || fieldTypeString == "bytes" || fieldTypeString == "fixed") {
				// Pass the entire avroFieldMap as it contains "type", "logicalType", etc.
				bqFieldType, bqFieldSchema, err = convertAvroTypeToBigQuery(avroFieldMap)
				if err == nil && fieldTypeString == "bytes" { // For bytes-decimal logical type
					precision, scale, _ = checkPrecisionScale(avroFieldMap)
				}
			} else if fieldTypeString == "record" {
				recordFieldsData, fieldsOk := avroFieldMap["fields"].([]interface{})
				if !fieldsOk {
					return nil, fmt.Errorf("field '%s' is 'record' type but 'fields' attribute is missing or invalid", fieldName)
				}
				recordFields, errConvert := convertAvroToBigQuery(map[string]interface{}{"fields": recordFieldsData})
				if errConvert != nil {
					return nil, fmt.Errorf("error converting inline record for field '%s': %w", fieldName, errConvert)
				}
				bqFieldType = model.RecordFieldType
				bqFieldSchema = recordFields // Assign converted sub-fields
			} else { // True primitive string type or a named type
				bqFieldType, err = convertAvroStringTypeToBigQuery(fieldTypeString)
			}

			if err != nil {
				return nil, fmt.Errorf("error converting type for field '%s': %w", fieldName, err)
			}

			fieldMode := "REQUIRED"
			if strings.ToUpper(optionalMode) == "NULLABLE" {
				fieldMode = "NULLABLE"
			}

			newField := &model.FieldSchema{
				Name:        fieldName,
				Type:        bqFieldType,
				Schema:      bqFieldSchema,
				Description: optionalDescription,
				Mode:        fieldMode,
				Precision:   precision,
				Scale:       scale,
				PolicyTags:  parsedPolicyTags,
			}
			fields = append(fields, newField)

		case map[string]interface{}: // Type is a complex object e.g. {"type": "array", ...} or {"type": "long", "logicalType": ...}
			fieldTypeMap := fieldTypeActual
			mode := "REQUIRED"
			if strings.ToUpper(optionalMode) == "NULLABLE" {
				mode = "NULLABLE"
			}
			precision := int64(0)
			scale := int64(0)

			typeNameFromMap, _ := fieldTypeMap["type"].(string)
			if typeNameFromMap == "bytes" {
				precision, scale, _ = checkPrecisionScale(fieldTypeMap)
			}
			if typeNameFromMap == "array" || typeNameFromMap == "map" {
				mode = "REPEATED" // This mode applies to the field type itself
			}

			bqFieldType, bqFieldSchema, err := convertAvroTypeToBigQuery(fieldTypeMap)
			if err != nil {
				return nil, fmt.Errorf("error converting map type for field '%s': %w", fieldName, err)
			}

			newField := &model.FieldSchema{
				Name:        fieldName,
				Type:        bqFieldType,
				Schema:      bqFieldSchema,
				Description: optionalDescription,
				Mode:        mode,
				Precision:   precision,
				Scale:       scale,
				PolicyTags:  parsedPolicyTags,
			}
			fields = append(fields, newField)

		default: // Unrecognised avro field type is treated as string type
			newField := &model.FieldSchema{
				Name:        fieldName,
				Type:        model.StringFieldType,
				Description: optionalDescription,
				Mode:        "REQUIRED",
				PolicyTags:  parsedPolicyTags,
			}
			// If optionalMode hint was NULLABLE, apply it
			if strings.ToUpper(optionalMode) == "NULLABLE" {
				newField.Mode = "NULLABLE"
			}
			fields = append(fields, newField)
		}
	}
	return fields, nil
}

func convertAvroStringTypeToBigQuery(avroTypeString string) (model.FieldType, error) {
	switch strings.ToLower(avroTypeString) {
	case "null":
		return model.StringFieldType, nil
	case "boolean":
		return model.BooleanFieldType, nil
	case "int":
		return model.IntegerFieldType, nil
	case "long":
		return model.IntegerFieldType, nil
	case "float":
		return model.FloatFieldType, nil
	case "double":
		return model.FloatFieldType, nil
	case "bytes":
		return model.BytesFieldType, nil
	case "string":
		return model.StringFieldType, nil
	case "enum":
		return model.StringFieldType, nil
	case "fixed":
		return model.BytesFieldType, nil
	case "record":
		return model.RecordFieldType, nil
	default:
		return model.StringFieldType, nil
	}
}

func convertAvroTypeToBigQuery(avroTypeDefinition map[string]interface{}) (model.FieldType, model.Schema, error) {
	baseTypeName, typeOk := avroTypeDefinition["type"].(string)
	if !typeOk {
		return "", nil, fmt.Errorf("avro type definition map is missing 'type' string attribute: %v", avroTypeDefinition)
	}

	logicalTypeVal, _ := avroTypeDefinition["logicalType"] // Can be nil if key doesn't exist

	switch baseTypeName {
	case "null":
		return model.StringFieldType, nil, nil
	case "fixed":
		return model.BytesFieldType, nil, nil
	case "bytes":
		if ltStr, ok := logicalTypeVal.(string); ok && ltStr == "decimal" {
			precision, scale, hasPrec := checkPrecisionScale(avroTypeDefinition)
			if !hasPrec {
				return "", nil, fmt.Errorf("decimal logical type requires a 'precision' attribute")
			}
			if scale >= 0 && 0 <= (precision-scale) && (precision-scale) <= 29 && scale <= 9 && precision <= 38 {
				return model.NumericFieldType, nil, nil
			} else if scale >= 0 && 0 <= (precision-scale) && (precision-scale) <= 38 && scale <= 38 && precision <= 76 {
				return model.BigNumericFieldType, nil, nil
			} else {
				return "", nil, fmt.Errorf("decimal with precision %d and scale %d does not fit BigQuery NUMERIC or BIGNUMERIC", precision, scale)
			}
		}
		return model.BytesFieldType, nil, nil
	case "int":
		if ltStr, ok := logicalTypeVal.(string); ok {
			switch ltStr {
			case "date":
				return model.DateFieldType, nil, nil
			case "time-millis":
				return model.TimeFieldType, nil, nil
			}
		}
		return model.IntegerFieldType, nil, nil
	case "long":
		if logicalTypeVal != nil {
			if ltStr, ok := logicalTypeVal.(string); ok {
				switch ltStr {
				case "time-micros":
					return model.TimeFieldType, nil, nil
				case "timestamp-micros":
					return model.TimestampFieldType, nil, nil
				case "local-timestamp-micros":
					return model.DateTimeFieldType, nil, nil
				}
			}
		}
		return model.IntegerFieldType, nil, nil
	case "boolean":
		return model.BooleanFieldType, nil, nil
	case "float":
		return model.FloatFieldType, nil, nil
	case "double":
		return model.FloatFieldType, nil, nil
	case "string":
		// handling for array of strings as type:
		// "type": { "type": "array", "items": { "type": "string", ... (this is not handled here, but in "array" case)
		// This 'string' case is for when baseTypeName is "string"
		if sqlType, ok := avroTypeDefinition["sqlType"].(string); ok && strings.ToLower(sqlType) == "json" {
			return model.JSONFieldType, nil, nil
		}
		return model.StringFieldType, nil, nil
	case "enum":
		return model.StringFieldType, nil, nil
	case "array":
		itemsDef := avroTypeDefinition["items"]
		switch items := itemsDef.(type) {
		case string: // Array of simple named types e.g. "items": "string"
			itemBqType, err := convertAvroStringTypeToBigQuery(items)
			if err != nil {
				return "", nil, fmt.Errorf("error converting array item type '%s': %w", items, err)
			}
			// This function returns the *item* type. Mode REPEATED is set by caller.
			return itemBqType, nil, nil // Schema is nil for array of primitives
		case map[string]interface{}: // Array of complex types e.g. "items": {"type": "record", ...}
			// The type of the array elements is derived from 'items' map.
			itemBqType, itemBqSchema, err := convertAvroTypeToBigQuery(items)
			if err != nil {
				return "", nil, fmt.Errorf("error converting complex array items: %w", err)
			}
			return itemBqType, itemBqSchema, nil
		default:
			return "", nil, fmt.Errorf("unsupported Avro array 'items' type: %T", itemsDef)
		}
	case "map":
		// Avro map keys are strings. BQ maps are usually array of struct<key, value>.
		// This function should return the type of the STRUCT, and its schema.
		// The REPEATED mode is handled by the caller.
		valuesDef, ok := avroTypeDefinition["values"]
		if !ok {
			return "", nil, fmt.Errorf("map definition missing 'values' attribute: %v", avroTypeDefinition)
		}

		var valueBqType model.FieldType
		var valueBqSchema model.Schema
		var errConv error

		switch v := valuesDef.(type) {
		case string:
			valueBqType, errConv = convertAvroStringTypeToBigQuery(v)
		case map[string]interface{}:
			valueBqType, valueBqSchema, errConv = convertAvroTypeToBigQuery(v)
		default:
			errConv = fmt.Errorf("unsupported avro map 'values' type: %T", valuesDef)
		}
		if errConv != nil {
			return "", nil, errConv
		}
		// Schema for the map entry struct: {key: STRING, value: <value_type>}
		mapEntryFields := []*model.FieldSchema{
			{Name: "key", Type: model.StringFieldType, Mode: "REQUIRED"}, // Or "NULLABLE" depending on BQ preference
			{Name: "value", Type: valueBqType, Schema: valueBqSchema, Mode: "NULLABLE"},
		}
		return model.RecordFieldType, mapEntryFields, nil // Type is RECORD (for the struct), schema describes the struct

	case "record":
		fieldsData, ok := avroTypeDefinition["fields"].([]interface{})
		if !ok {
			return "", nil, fmt.Errorf("inline record definition missing 'fields': %v", avroTypeDefinition)
		}
		recordFields, err := convertAvroToBigQuery(map[string]interface{}{"fields": fieldsData})
		if err != nil {
			return "", nil, fmt.Errorf("error converting fields of inline record: %w", err)
		}
		return model.RecordFieldType, recordFields, nil
	default:
		// default for unrecognised type in this function
		return model.RecordFieldType, nil, fmt.Errorf("unsupported avro type: %s", baseTypeName)
	}
}
