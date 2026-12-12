package scan_tester

import "fmt"

func ErrorSpec(
	code string,
	schema string,
) string {
	return fmt.Sprintf(
		`info:
  title: Test
paths:
  /api/document:
    post:
      operationId: postDocument
      responses:
        "200":
          description: Stored.
        "%s":
          description: Failed.
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/%s"
components:
  schemas:
    %s:
      type: object
`,
		code,
		schema,
		schema,
	)
}
