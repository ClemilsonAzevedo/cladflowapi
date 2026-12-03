package postgres

import (
	"reflect"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/uid"
	"gorm.io/gorm"
)

func RegisterULIDPlugin(db *gorm.DB) {
	_ = db.Callback().Create().Before("gorm:create").Register("ulid:before_create", func(db *gorm.DB) {
		if db.Statement == nil || db.Statement.ReflectValue.Kind() == reflect.Invalid {
			return
		}
		val := db.Statement.ReflectValue
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		if val.Kind() == reflect.Slice {
			for i := 0; i < val.Len(); i++ {
				elem := val.Index(i)
				if elem.Kind() == reflect.Ptr {
					elem = elem.Elem()
				}
				setIDIfEmpty(elem)
			}
			return
		}
		setIDIfEmpty(val)
	})
}

func setIDIfEmpty(val reflect.Value) {
	if val.Kind() != reflect.Struct {
		return
	}
	f := val.FieldByName("ID")
	if !f.IsValid() || f.Kind() != reflect.String {
		return
	}
	if f.String() == "" {
		f.SetString(uid.New())
	}
}
