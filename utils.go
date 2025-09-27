package di

import "reflect"

func BindObject(instanceName string, object any) error {
	return binderObj.BindClassName(instanceName, object)
}

func GetInjectedObject(instanceName string) (any, error) {
	return injectorObj.GetClassName(instanceName)
}

func ConfigObject(obj any) error {
	objType := reflect.TypeOf(obj).Elem()
	objValue := reflect.ValueOf(obj).Elem()
	if objType.Kind() != reflect.Struct {
		return ErrArgumentIsNotStruct
	}

	fieldCounts := objType.NumField()
	for i := range fieldCounts {
		field := objType.Field(i)
		tag := field.Tag.Get("inject")
		if tag == "" {
			continue
		}
		obj, err := injectorObj.GetClassName(tag)
		if err != nil {
			return err
		}
		tgtField := objValue.Field(i)
		if tgtField.CanSet() {
			tgtField.Set(reflect.ValueOf(obj))
		}
	}
	return nil
}
