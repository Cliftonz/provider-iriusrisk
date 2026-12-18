<!--
SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors

SPDX-License-Identifier: Apache-2.0
-->

# Draft: `CustomDeliveryServerRequest.username` is typed as an integer

Status: draft, not filed. Target: `iriusrisk/iriusrisk-api`. Tracks SPEC section 15 item 3 and decision R116.

Before filing:

- Search open and closed issues in `iriusrisk/iriusrisk-api` for "CustomDeliveryServerRequest" and "username" so this is not a duplicate.
- Read the repository's contributing guidance and issue templates, and reshape the text below to match them.
- Check that the newest spec version under `docs/v2/` still has the defect (rerun the `yq` command below).

Everything below the line is the text to paste.

---

Title: `CustomDeliveryServerRequest.username` is typed as integer; an SMTP username is a string

### Affected specs

- `docs/v2/2.7.0/iriusrisk-api.yaml`
- `docs/v2/2.8.0/iriusrisk-api.yaml`

Path: `components.schemas.CustomDeliveryServerRequest.properties.username`, used by `PUT /api/v2/email/settings` (operationId `updateEmailSettings`) through `UpdateEmailSettingsRequest.customDeliveryServer`.

### Actual

```yaml
username:
  type: integer
  format: int32
  description: Username required to access the custom email service.
  example: user@company.com
  maximum: 255
  minimum: 0
```

The example value `user@company.com` is not an integer, so the schema contradicts itself.

### Expected

The username is a string. The response side of the same endpoint already says so: `CustomDeliveryServerResponse.properties.username` is `type: string` with the same example, `user@company.com`. Every other `username` property in the spec is a string; this is the only integer.

### Reproducer

Check the schemas:

```sh
curl -sSfLO https://raw.githubusercontent.com/iriusrisk/iriusrisk-api/main/docs/v2/2.8.0/iriusrisk-api.yaml
yq '.components.schemas.CustomDeliveryServerRequest.properties.username.type' iriusrisk-api.yaml
# integer
yq '.components.schemas.CustomDeliveryServerResponse.properties.username.type' iriusrisk-api.yaml
# string
```

Generate a Go client with oapi-codegen v2.9.0 from this spec. The request model comes out as:

```go
type CustomDeliveryServerRequest struct {
	...
	// Example: user@company.com
	Username *int32 `json:"username,omitempty"`
}
```

A client built on that type cannot express this request, which is what configuring a custom SMTP server needs:

```sh
curl -X PUT "https://<tenant>.iriusrisk.com/api/v2/email/settings" \
  -H "api-token: $IRIUSRISK_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "deliveryEnabled": true,
    "deliveryServer": "custom",
    "customDeliveryServer": {
      "host": "mail.company.com",
      "port": 587,
      "username": "user@company.com",
      "password": "example",
      "enableSSLTLS": false,
      "enableStartTLS": true
    },
    "defaultSender": "noreply@company.com"
  }'
```

### Impact on generated clients

Typed clients generated from the spec get a numeric `username` field on the request model. Users can't set a normal SMTP username through them, and the model doesn't match the string that `GET /api/v2/email/settings` returns, so a read-then-write round trip fails to compile or fails at serialisation. Client authors have to bypass the generated model and build the JSON body by hand, or patch the spec before generating.

### Suggested fix

Change the property to a string:

```yaml
username:
  type: string
  description: Username required to access the custom email service.
  example: user@company.com
```
