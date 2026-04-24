package main

import (
	_ "embed"
	"os"
	"testing"
)

//go:embed test-resources/expected-json.json
var expectedJson []byte

//go:embed test-resources/expected-json-with-policy-tags.json
var expectedJsonWithPolicyTags []byte

func TestAvroToBq(t *testing.T) {
	var gotExitCode int
	exit = func(code int) {
		gotExitCode = code
	}
	defer func() { exit = os.Exit }()

	resultingSchemaName, resultingJsonData, err := AvroToBq("test-resources/test-schema.avsc")
	if err != nil {
		t.Fatal("Failed to run AvroToBq:", err)
	}

	expectedSchemaName := "EnrichedRoomsTest"
	resultingJsonDataString := string(resultingJsonData)
	expectedJsonDataString := string(expectedJson)

	if resultingSchemaName != expectedSchemaName {
		t.Errorf("Avro_to_bq(\"test-resources/test-schema.avsc\") validation failed; expected %s, got %s", expectedSchemaName, resultingSchemaName)
	}

	if resultingJsonDataString != expectedJsonDataString {
		t.Errorf("Avro_to_bq(\"test-resources/test-schema.avsc\") validation failed; expected = %s; got %s", expectedJsonDataString, resultingJsonDataString)
	}

	if gotExitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", gotExitCode)
	}
}

func TestAvroToBqWithPolicyTags(t *testing.T) {
	var gotExitCode int
	exit = func(code int) {
		gotExitCode = code
	}
	defer func() { exit = os.Exit }()

	resultingSchemaName, resultingJsonData, err := AvroToBq("test-resources/test-schema-with-policy-tags.avsc")
	if err != nil {
		t.Fatal("Failed to run AvroToBq:", err)
	}

	expectedSchemaName := "SupplyAuditTest"
	resultingJsonDataString := string(resultingJsonData)
	expectedJsonDataString := string(expectedJsonWithPolicyTags)

	if resultingSchemaName != expectedSchemaName {
		t.Errorf("Avro_to_bq(\"test-resources/test-schema-with-policy-tags.avsc\") validation failed; expected %s, got %s", expectedSchemaName, resultingSchemaName)
	}

	if resultingJsonDataString != expectedJsonDataString {
		t.Errorf("Avro_to_bq(\"test-resources/test-schema-with-policy-tags.avsc\") validation failed; expected = %s; got %s", expectedJsonDataString, resultingJsonDataString)
	}

	if gotExitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", gotExitCode)
	}
}

func TestMainFunctionWithEnoughArgs_ButFileDoesNotExist(t *testing.T) {
	var gotExitCode int
	exit = func(code int) {
		gotExitCode = code
	}
	defer func() { exit = os.Exit }()

	origArgs := os.Args
	defer func() { os.Args = origArgs }()
	os.Args = []string{"make", "generate-bigquery", "file=some-random-path"}

	main()

	if gotExitCode != 1 {
		t.Errorf("Expected exit code 1, got %d", gotExitCode)
	}
}

func TestMainFunctionWithNotEnoughArgs(t *testing.T) {
	var gotExitCode int
	exit = func(code int) {
		gotExitCode = code
	}
	defer func() { exit = os.Exit }()

	origArgs := os.Args
	defer func() { os.Args = origArgs }()
	os.Args = []string{"make", "generate-bigquery"}

	main()

	if gotExitCode != 1 {
		t.Errorf("Expected exit code 1, got %d", gotExitCode)
	}
}
