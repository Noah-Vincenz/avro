package schemas

import _ "embed"

//go:embed schemas/users/user/user.avsc
var UserSchemaData []byte

//go:embed schemas/ecommerce/order/order.avsc
var OrderSchemaData []byte

//go:embed schemas/platform/audit-event/audit_event.avsc
var AuditEventSchemaData []byte
