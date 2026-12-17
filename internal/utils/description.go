package utils

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)
func WithDescription(attr schema.Attribute, description string) schema.Attribute {
	value := reflect.ValueOf(attr)
	if value.Kind() != reflect.Struct {
		return attr
	}

	writable := reflect.New(value.Type()).Elem()
	writable.Set(value)

	descriptionField := writable.FieldByName("Description")
	markdownField := writable.FieldByName("MarkdownDescription")
	if !descriptionField.IsValid() || !markdownField.IsValid() ||
		!descriptionField.CanSet() || !markdownField.CanSet() {
		return attr
	}

	descriptionField.SetString(description)
	markdownField.SetString(description)

	return writable.Interface().(schema.Attribute)
}
