package docs

// Dummy docs implementation to allow build to pass
import "github.com/swaggo/swag"

type s struct{}

func (s *s) ReadDoc() string {
	return "{}"
}

func (s *s) SwaggerInfo() *swag.Spec {
	return &swag.Spec{
		InfoInstanceName: "swagger",
		SwaggerTemplate:  "{}",
	}
}

func init() {
	swag.Register(swag.Name, &s{})
}
