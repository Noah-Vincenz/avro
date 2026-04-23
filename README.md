# Avro Schema Registry Template

A reusable template for managing Apache Avro schemas with automated code generation for Go, Java, and BigQuery.
Define your schemas once as `.avsc` files, and this pipeline generates type-safe structs, classes, and BigQuery table definitions automatically.
Ships with CI/CD that publishes artifacts on every merge to `main`.

-----

## Table of Contents

- [Quick Start](#quick-start)
- [Adding Your Own Schemas](#adding-your-own-schemas)
- [End-to-End Example](#end-to-end-example)
- [Core Commands](#core-commands)
- [Avro to BigQuery Type Mapping](#avro-to-bigquery-type-mapping)
- [Artifact Generation](#artifact-generation)
    - [Go](#go)
    - [Java](#java)
    - [BigQuery](#bigquery)
- [CI/CD Setup](#cicd-setup)
- [Consuming Generated Artifacts](#consuming-generated-artifacts)
- [Testing](#testing)

-----

## Quick Start

1. Click **"Use this template"** on GitHub (or fork the repo)
2. Clone your new repository
3. Replace the example schemas in `pkg/schemas/` with your own `.avsc` files
4. Update `go.mod` module path to match your repository (e.g. `github.com/YOUR-ORG/avro`)
5. Update the import path in `pkg/avro_to_bq_schema/avro_to_bq_schema.go` to match
6. Run `make generate-all` to generate Go, Java, and BigQuery artifacts
7. Push — CI/CD handles the rest

-----

## Adding Your Own Schemas

1. Create a new directory under `pkg/schemas/` for your schema domain:
   ```
   pkg/schemas/your-domain/your-schema/
   ```

2. Add your `.avsc` file inside it:
   ```
   pkg/schemas/your-domain/your-schema/your_schema.avsc
   ```

3. Run the generators:
   ```sh
   make generate-go
   make generate-bigquery file=pkg/schemas/your-domain/your-schema/your_schema.avsc
   ```

4. If you use the `go:embed` pattern, update `pkg/schemas.go` with your new schema path.

> **Important:** Each schema must reside in its own dedicated directory to prevent Go struct name clashes.

-----

## End-to-End Example

Here is the pipeline from schema definition through to generated artifacts, using the Order schema as an example.

**1. Define the Avro schema** (`pkg/schemas/ecommerce/order/order.avsc`):

```json
{
  "type": "record",
  "namespace": "com.example.ecommerce.v1",
  "name": "Order",
  "fields": [
    {"name": "order_id", "type": "string", "doc": "Unique order identifier."},
    {
      "name": "status",
      "type": {"type": "enum", "name": "OrderStatus", "symbols": ["PENDING", "CONFIRMED", "SHIPPED", "DELIVERED", "CANCELLED"]},
      "doc": "Current status of the order."
    },
    {
      "name": "total_amount",
      "type": {"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2},
      "doc": "Total monetary amount of the order."
    }
  ]
}
```

**2. Generate Go structs** (`make generate-go`):

```go
type Order struct {
    Order_id     string      `json:"order_id"`
    Status       OrderStatus `json:"status"`
    Total_amount Bytes       `json:"total_amount"`
}
```

Enums become typed constants with string conversion:

```go
type OrderStatus int32

const (
    OrderStatusPENDING   OrderStatus = 0
    OrderStatusCONFIRMED OrderStatus = 1
    OrderStatusSHIPPED   OrderStatus = 2
    // ...
)
```

**3. Generate BigQuery JSON** (`make generate-bigquery file=pkg/schemas/ecommerce/order/order.avsc`):

```json
[
  {"name": "order_id", "type": "STRING", "mode": "REQUIRED", "description": "Unique order identifier."},
  {"name": "status", "type": "STRING", "mode": "REQUIRED", "description": "Current status of the order."},
  {"name": "total_amount", "type": "NUMERIC", "mode": "REQUIRED", "description": "Total monetary amount of the order.", "precision": 10, "scale": 2}
]
```

> Avro enums map to `STRING` in BigQuery. See the full example schemas in `pkg/schemas/` for more features including nested records, arrays, maps, nullable fields, and policy tags.

-----

## Core Commands

| Command | Description |
| :--- | :--- |
| `make test` | Runs all validation tests. |
| `make generate-go` | Generates Go struct files from `.avsc` schemas. |
| `make generate-java` | Generates Java class files from `.avsc` schemas. |
| `make generate-bigquery file=<path>`| Generates BigQuery JSON schema files. Accepts a file or directory. |
| `make generate-all` | Runs all `generate-*` commands in a single step. |

-----

## Avro to BigQuery Type Mapping

Schemas in this repository can be automatically converted to BigQuery JSON definitions. Below are the standard conventions for mapping Avro types to BigQuery types.

For more detailed examples, refer to `pkg/avro_to_bq_schema/avro_to_bq_schema_test.go` and its test fixtures.

| Data Type / Feature                     | Avro Representation | BigQuery JSON Schema |
|:----------------------------------------| :--- | :--- |
| **Timestamp (Preferred)**               | <pre lang="json"><code>"type": {<br>  "type": "long",<br>  "logicalType": "timestamp-micros"<br>}</code></pre> | <pre lang="json"><code>"type": "TIMESTAMP"</code></pre> |
| **DateTime (Preferably Use Timestamp)** | <pre lang="json"><code>"type": {<br>  "type": "long",<br>  "logicalType": "local-timestamp-micros"<br>}</code></pre> | <pre lang="json"><code>"type": "DATETIME"</code></pre> |
| **Date**                                | <pre lang="json"><code>"type": {<br>  "type": "int",<br>  "logicalType": "date"<br>}</code></pre> | <pre lang="json"><code>"type": "DATE"</code></pre> |
| **Nullable Field for Nested Types**     | <pre lang="json"><code>"type": [<br>  "null",<br>  {<br>    "type": "int",<br>    "logicalType": "date"<br>  }<br>]</code></pre> | <pre lang="json"><code>"type": "DATE",<br>"mode": "NULLABLE"</code></pre> |
| **Descriptions**                        | <pre lang="json"><code>"name": "point_of_sale",<br>"type": "string",<br>"doc": "The country code..."</code></pre> | <pre lang="json"><code>"name": "point_of_sale",<br>"type": "STRING",<br>"description": "The country code..."</code></pre>|

-----

## Artifact Generation

This repository automatically generates code and schema definitions from the source `.avsc` files.

### Go

Generates Go struct files from the schemas. The CI/CD pipeline runs this automatically. Generated Go structs are source-controlled alongside their `.avsc` schema.

```sh
make generate-go
```

Other Go projects import the generated structs by referencing this module in their `go.mod`.

#### Embedded Schemas

The file `pkg/schemas.go` uses Go's `go:embed` directive to bundle the raw `.avsc` files into the compiled binary. This gives consumers runtime access to the canonical Avro schema definitions — useful for schema registry integration, message validation, or dynamic deserialization.

```go
import _ "embed"

//go:embed schemas/users/user/user.avsc
var UserSchemaData []byte

//go:embed schemas/ecommerce/order/order.avsc
var OrderSchemaData []byte
```

When adding a new schema, add a corresponding `//go:embed` variable to `pkg/schemas.go`. Follow the naming convention `{SchemaName}SchemaData`.

### Java

Generates Java class files from the schemas.

```sh
make generate-java
```

The build pipeline publishes a JAR file to GitHub Packages. Generated files (in `build/generated-main-avro-java/`) are **not** source-controlled.

- **Snapshot versions** are published from feature branches.
- **Release versions** are published from the `main` branch.

Add the GitHub Packages repository and dependency to your `build.gradle` to use the generated classes.

### BigQuery

Generates BigQuery-compatible JSON schema files from `.avsc` schemas.

```sh
# generate for a single file
make generate-bigquery file=pkg/schemas/ecommerce/order/order.avsc

# generate for all files in a directory
make generate-bigquery file=pkg/schemas/
```

Generated JSON files are placed in `generated-json/` and should be source-controlled. Review the output to verify types, add descriptions, and configure policy tags as needed.

#### Policy Tags

BigQuery supports column-level security through policy tags. You can annotate fields with `bqPolicyTags` in your `.avsc` file to include policy tag references in the generated BigQuery JSON.

Add the annotation to any field:

```json
{
  "name": "ip_address",
  "type": ["null", "string"],
  "default": null,
  "doc": "IP address of the actor.",
  "bqPolicyTags": {
    "names": ["projects/YOUR_PROJECT/locations/YOUR_LOCATION/taxonomies/YOUR_TAXONOMY/policyTags/YOUR_TAG"]
  }
}
```

This generates a `policyTags` block in the BigQuery JSON output:

```json
{
  "name": "ip_address",
  "type": "STRING",
  "mode": "NULLABLE",
  "description": "IP address of the actor.",
  "policyTags": {
    "names": ["projects/YOUR_PROJECT/locations/YOUR_LOCATION/taxonomies/YOUR_TAXONOMY/policyTags/YOUR_TAG"]
  }
}
```

Replace the placeholder path with your actual GCP Data Catalog taxonomy path. You can find these in the Google Cloud Console under **Data Catalog > Policy Tags**. See `pkg/schemas/platform/audit-event/audit_event.avsc` for a working example.

-----

## CI/CD Setup

The included GitHub Actions workflow (`.github/workflows/ci-cd.yml`) handles:

1. **Go generation** — auto-generates and commits Go structs on PRs
2. **Java build & publish** — builds JAR and publishes to GitHub Packages
3. **Tests** — runs `go test ./...`
4. **Version bump** — auto-increments the patch version on `main`

### Required secrets

| Secret | Purpose |
| :--- | :--- |
| `REPO_PAT` | Personal access token with `contents: write` permission, used for version bump commits. |

`GITHUB_TOKEN` is provided automatically by GitHub Actions for publishing to GitHub Packages.

### Setting up `REPO_PAT`

The version bump job needs a Personal Access Token (PAT) because the default `GITHUB_TOKEN` cannot trigger subsequent workflow runs. To create one:

1. Go to **GitHub → Settings → Developer settings → Personal access tokens → Fine-grained tokens**
2. Click **Generate new token**
3. Set an **expiration date** (90 days recommended — you'll need to rotate it when it expires)
4. Under **Repository access**, select **Only select repositories** and choose your avro repository
5. Under **Permissions → Repository permissions**, grant **Contents: Read and write**
6. Click **Generate token** and copy the value
7. In your repository, go to **Settings → Secrets and variables → Actions**
8. Click **New repository secret**, name it `REPO_PAT`, and paste the token value

-----

## Consuming Generated Artifacts

### Go

```sh
go get github.com/YOUR-ORG/avro@v1.0.0
```

Then import the schema package:
```go
import "github.com/YOUR-ORG/avro/pkg/schemas/ecommerce/order"
```

### Java

GitHub Packages requires authentication even for public repositories. Consumers need a GitHub PAT with `read:packages` scope. Set `GITHUB_ACTOR` to your GitHub username and `GITHUB_TOKEN` to the PAT value.

Add the GitHub Packages repository to your `build.gradle`:
```groovy
repositories {
    maven {
        url = uri("https://maven.pkg.github.com/YOUR-ORG/avro")
        credentials {
            username = System.getenv("GITHUB_ACTOR")
            password = System.getenv("GITHUB_TOKEN")
        }
    }
}

dependencies {
    implementation "com.github.your-org:avro:1.0.0"
}
```

-----

## Testing

```sh
make test
```

-----

## Project Structure

```
pkg/
  schemas/                          # your Avro schema definitions
    users/user/user.avsc            # example: User schema
    ecommerce/order/order.avsc      # example: Order schema
    platform/audit-event/...        # example: AuditEvent schema
  avro_to_bq_schema/                # Avro-to-BigQuery converter (generic)
    model/                          # BigQuery schema data model
    test-resources/                 # test fixtures
  schemas.go                        # go:embed for schema files
generated-json/                     # generated BigQuery JSON schemas
build.gradle                        # Java/Avro Gradle build
Makefile                            # build commands
.github/workflows/ci-cd.yml        # CI/CD pipeline
```

-----

## License

[MIT](LICENSE)
